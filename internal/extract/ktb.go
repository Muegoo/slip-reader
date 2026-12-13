package extract

import (
	"regexp"
	"strings"

	"github.com/Muegoo/slip-reader/internal/kind"
)

// ktb แกะสลิปจากแอป Krungthai NEXT
//
// layout: Krungthai / กรุงไทย / โอนเงินสำเร็จ / รหัสอ้างอิง ... / จาก / ชื่อผู้ส่ง / กรุงไทย / เลขบัญชี / ไปยัง / ชื่อผู้รับ / ธนาคารหรือพร้อมเพย์ / เลขบัญชี / จำนวนเงิน / ค่าธรรมเนียม / วันที่ทำรายการ
type ktb struct{}

var ktbRefPattern = regexp.MustCompile(`^[0-9A-Za-z]{10,}$`)

func (ktb) Extract(lines []string) Result {
	r := emptyResult(kind.DocTransfer)

	if v, ok := amountAfter(lines, "จำนวนเงิน"); ok {
		r.AmountSatang, r.AmountLevel = v, kind.High
	}
	if t, ok := firstDate(lines); ok {
		r.OccurredAt, r.OccurredAtLevel = t, kind.High
	}
	if i := indexOf(lines, "ไปยัง"); i >= 0 {
		if name, ok := nextTextLine(lines, i); ok {
			r.Counterparty, r.CounterpartyLevel = name, kind.High
		}
	}
	if ref, ok := valueAfterLabel(lines, "รหัสอ้างอิง"); ok {
		ref = strings.TrimSpace(ref)
		if ktbRefPattern.MatchString(ref) {
			r.Ref = ref
		}
	}
	return r
}
