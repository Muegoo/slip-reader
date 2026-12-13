package extract

import (
	"strings"

	"github.com/Muegoo/slip-reader/internal/amount"
	"github.com/Muegoo/slip-reader/internal/kind"
)

// generic คือตัวสำรองเมื่อไม่รู้จัก issuer — อ่านได้เท่าที่อ่านได้แล้วให้ผู้ใช้เติม ดีกว่าโยน error ทิ้ง
//
// ทุกอย่างที่หาเจอได้ level low เพราะไม่รู้ layout จึงไม่กล้ามั่นใจ
// และไม่พยายามเดาชื่อคู่ค้าเลย — ชื่อผิดแล้วบันทึกไปเงียบ ๆ แย่กว่าให้ผู้ใช้พิมพ์เอง
type generic struct{}

// คำนำหน้ายอดที่พบบนสลิปไทย เรียงจากเฉพาะเจาะจงไปทั่วไป — "จำนวน" ต้องมาหลัง "จำนวนเงินที่ชำระ" และ "ยอดชำระทั้งหมด"
// ไม่งั้นจะไปจับบรรทัด "จำนวนสลากฯ 10 ใบ" แล้วอ่านผิดเป็น 10 บาท
var genericAmountLabels = []string{"ยอดชำระทั้งหมด", "ยอดชำระ", "จำนวนเงินที่ชำระ", "ยอดสุทธิ", "จำนวนเงิน", "จำนวน", "ยอดรวม"}

func (generic) Extract(lines []string) Result {
	r := emptyResult(kind.DocUnknown)

	filtered := withoutNonMoneyCounts(lines)
	for _, label := range genericAmountLabels {
		if v, ok := genericAmountAfter(filtered, label); ok {
			r.AmountSatang, r.AmountLevel = v, kind.Low
			break
		}
	}
	if t, ok := firstDate(lines); ok {
		r.OccurredAt, r.OccurredAtLevel = t, kind.Low
	}
	return r
}

// withoutNonMoneyCounts ตัดบรรทัดที่เป็นจำนวนหน่วยสิ่งของ (เช่น "10 ใบ", "จำนวนสลากฯ", "2 ชิ้น")
// เพื่อไม่ให้ fallback extractor เดาจำนวนชิ้น/ใบสลากเป็นยอดเงิน
func withoutNonMoneyCounts(lines []string) []string {
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.Contains(line, "จำนวนสลาก") || strings.Contains(line, "ใบ") || strings.Contains(line, "ชิ้น") || strings.Contains(line, "ชั้น") {
			continue
		}
		kept = append(kept, line)
	}
	return kept
}

func genericAmountAfter(lines []string, keyword string) (amount.Satang, bool) {
	if v, ok := amountAfter(lines, keyword); ok {
		return v, true
	}
	return 0, false
}
