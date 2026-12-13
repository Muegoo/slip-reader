package extract

import (
	"regexp"
	"strings"

	"github.com/Muegoo/slip-reader/internal/kind"
)

// kbank แกะสลิปจากแอป K PLUS
//
// layout: หัว / K+ / วันเวลา / ชื่อผู้ส่ง / ธ.กสิกรไทย / เลขบัญชีผู้ส่ง / ชื่อผู้รับ / ... / เลขที่รายการ: / จำนวน: / ค่าธรรมเนียม:
// ทุกใบเป็นเงินออกจากบัญชี ไม่ว่าหัวจะเขียน โอน/ชำระ/จ่ายบิล/เติมเงิน จึงเป็น transfer ทั้งหมด
type kbank struct{}

// เลขที่รายการของ K PLUS เช่น 672878907298DQR65814 หรือตัวเลขล้วน 18 หลัก
var kbankRefPattern = regexp.MustCompile(`^[0-9A-Z]{15,}$`)

// รหัสร้านค้า/ผู้รับที่เป็นตัวเลขหรือรหัสยาว เช่น 000002206803744, M0000000001116941278
var kbankIDPattern = regexp.MustCompile(`^[A-Z]?\d{8,}[A-Z0-9]*$`)

func (kbank) Extract(lines []string) Result {
	r := emptyResult(kind.DocTransfer)

	if v, ok := amountAfter(lines, "จำนวน"); ok {
		r.AmountSatang, r.AmountLevel = v, kind.High
	}
	if t, ok := firstDate(lines); ok {
		r.OccurredAt, r.OccurredAtLevel = t, kind.High
	}
	r.Counterparty, r.CounterpartyLevel = kbankCounterparty(lines)
	if ref, ok := valueAfterLabel(lines, "เลขที่รายการ"); ok && kbankRefPattern.MatchString(ref) {
		r.Ref = ref
	}
	return r
}

// kbankCounterparty: ผู้รับคือข้อความแรกหลังเลขบัญชีของผู้ส่ง (ข้ามโลโก้ธนาคารปลายทางเช่น "ttb")
// และต่อบรรทัดที่ 2 เฉพาะกรณีที่ชื่อผู้รับถูกตัดบรรทัดชัดเจน (วงเล็บไม่ปิด, ลงท้าย "/" หรือ "สาขา", หรือคำต่อชื่อบริษัท)
func kbankCounterparty(lines []string) (string, string) {
	for i, line := range lines {
		if looksLikeAccount(line) {
			if name, ok := kbankRecipientAfter(lines, i); ok {
				return name, kind.High
			}
			break
		}
	}
	if i := indexOf(lines, "ธ.กสิกรไทย"); i >= 0 {
		if name, ok := kbankRecipientAfter(lines, i); ok {
			return name, kind.Low
		}
	}
	return "", kind.Missing
}

func kbankRecipientAfter(lines []string, from int) (string, bool) {
	start := -1
	for j := from + 1; j < len(lines); j++ {
		line := strings.TrimSpace(lines[j])
		if isKBankStopLine(line) {
			break
		}
		if !isText(line) || isKBankNoiseLine(line) {
			continue
		}
		start = j
		break
	}
	if start < 0 {
		return "", false
	}

	first := strings.TrimSpace(lines[start])
	// ตรวจบรรทัดถัดไป (เผื่อข้ามโลโก้คั่น 1-2 บรรทัดเช่น PromptPay) เฉพาะกรณีที่ชื่อบรรทัดแรกถูกตัดชัดเจน
	for j := start + 1; j <= start+3 && j < len(lines); j++ {
		next := strings.TrimSpace(lines[j])
		if isKBankStopLine(next) {
			break
		}
		if !isText(next) || isKBankNoiseLine(next) {
			continue
		}
		if shouldJoinKBankName(first, next) {
			return joinKBankName(first, next), true
		}
		break
	}
	return first, true
}

func isKBankStopLine(line string) bool {
	if line == "" {
		return false
	}
	if looksLikeAccount(line) || kbankIDPattern.MatchString(line) {
		return true
	}
	for _, prefix := range []string{
		"จำนวน", "ค่าธรรมเนียม", "คาธรรมเนียม", "เลขที่รายการ", "รหัสพร้อมเพย์",
		"รหัสร้านค้า", "บันทึกช่วยจำ", "สแกน", "ตรวจสอบสลิป",
		"ธ.", "ธนาคาร", "พร้อมเพย์", "พรัอมเพย์",
	} {
		if strings.HasPrefix(line, prefix) {
			// ยกเว้น "พร้อมเพย์ อี-วอลเล็ต" ซึ่งเป็นชื่อผู้รับจริงของ G-Wallet
			if strings.HasPrefix(line, "พร้อมเพย์ อี-วอลเล็ต") {
				return false
			}
			return true
		}
	}
	return false
}

func isKBankNoiseLine(line string) bool {
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "ttb", "utb", "make real change", "promptpay", "prompt pay",
		"k+", "scb", "bbl", "ktb", "bay", "gsb", "kkp", "uob", "dime", "dime!":
		return true
	default:
		return false
	}
}

func shouldJoinKBankName(first, next string) bool {
	// ห้ามต่อบรรทัดชื่อนิติบุคคลที่ K PLUS แสดงเป็นบรรทัดรองใต้ชื่อร้าน (เช่น บจก., บริษัท)
	for _, legal := range []string{"บจก.", "บริษัท", "หจก."} {
		if strings.HasPrefix(next, legal) {
			return false
		}
	}
	// วงเล็บเปิดแต่ยังไม่ปิด เช่น "TrueMoney Shop (กล้วยทอด" + "แดดเดียว)"
	if strings.Count(first, "(") > strings.Count(first, ")") {
		return true
	}
	// ลงท้ายด้วยตัวคั่นหรือคำว่าสาขา เช่น "พร้อมเพย์ อี-วอลเล็ต/" + "G-Wallet", "บางจาก กรีนเนท-สาขา" + "แจ้งวัฒนะ 2"
	if strings.HasSuffix(first, "/") || strings.HasSuffix(first, "-") || strings.HasSuffix(first, "สาขา") {
		return true
	}
	// คำต่อท้ายบริษัทภาษาอังกฤษ เช่น "SUPER TURTLE" + "PUBLIC LIMITED"
	upperNext := strings.ToUpper(next)
	if upperNext == "PUBLIC LIMITED" || upperNext == "LIMITED" || strings.HasPrefix(upperNext, "CO.,") || strings.HasPrefix(upperNext, "PUBLIC CO") {
		return true
	}
	return false
}

func joinKBankName(first, next string) string {
	if strings.HasSuffix(first, "/") {
		return first + " " + next
	}
	if strings.HasSuffix(first, "-") || strings.HasSuffix(first, "สาขา") {
		return first + next
	}
	return first + " " + next
}
