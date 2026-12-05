package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions"
	"app/models"
)

func TestPrintDatesAreWrittenInTheDocumentLanguage(t *testing.T) {
	d := date.Of(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC))

	if got := actions.PrintDate("th", d); got != "5 ธันวาคม 2569" {
		t.Errorf("Thai date = %q", got)
	}
	if got := actions.PrintDate("en", d); got != "5 December 2026" {
		t.Errorf("English date = %q", got)
	}
}

func TestPrintTitlesFollowTheTypeLanguageAndVatFlag(t *testing.T) {
	tests := []struct {
		typ      models.DocumentType
		vat      bool
		language string
		want     string
	}{
		{models.Quotation, false, "th", "ใบเสนอราคา"},
		{models.Quotation, false, "en", "Quotation"},
		{models.Invoice, false, "th", "ใบวางบิล/ใบแจ้งหนี้"},
		{models.Invoice, false, "en", "Billing Note / Invoice"},
		{models.Receipt, false, "th", "ใบเสร็จรับเงิน"},
		{models.Receipt, false, "en", "Receipt"},
		{models.Receipt, true, "th", "ใบเสร็จรับเงิน/ใบกำกับภาษี"},
		{models.Receipt, true, "en", "Receipt / Tax Invoice"},
		{models.Invoice, true, "th", "ใบวางบิล/ใบแจ้งหนี้"},
		{models.Invoice, true, "en", "Billing Note / Invoice"},
	}

	for _, tt := range tests {
		doc := models.Document{Type: tt.typ, VATRegistered: tt.vat, Language: tt.language}
		if got := actions.DocumentTitle(doc); got != tt.want {
			t.Errorf("%s vat=%v %s: title %q, want %q", tt.typ, tt.vat, tt.language, got, tt.want)
		}
	}
}

func TestPrintLabelsInBothLanguages(t *testing.T) {
	th, en := actions.LabelsFor("th"), actions.LabelsFor("en")

	pairs := []struct{ name, th, en, wantTH, wantEN string }{
		{"Number", th.Number, en.Number, "เลขที่", "No."},
		{"Date", th.Date, en.Date, "วันที่", "Date"},
		{"DueDate", th.DueDate, en.DueDate, "ครบกำหนด", "Due date"},
		{"ValidUntil", th.ValidUntil, en.ValidUntil, "ยืนราคาถึง", "Valid until"},
		{"Seller", th.Seller, en.Seller, "ผู้ขาย", "Seller"},
		{"Customer", th.Customer, en.Customer, "ลูกค้า", "Customer"},
		{"TaxID", th.TaxID, en.TaxID, "เลขประจำตัวผู้เสียภาษี", "Tax ID"},
		{"Position", th.Position, en.Position, "ลำดับ", "#"},
		{"Item", th.Item, en.Item, "รายการ", "Description"},
		{"Quantity", th.Quantity, en.Quantity, "จำนวน", "Qty"},
		{"Unit", th.Unit, en.Unit, "หน่วย", "Unit"},
		{"UnitPrice", th.UnitPrice, en.UnitPrice, "ราคาต่อหน่วย", "Unit price"},
		{"Amount", th.Amount, en.Amount, "จำนวนเงิน", "Amount"},
		{"Subtotal", th.Subtotal, en.Subtotal, "รวมเป็นเงิน", "Subtotal"},
		{"VAT", th.VAT, en.VAT, "ภาษีมูลค่าเพิ่ม", "VAT"},
		{"GrandTotal", th.GrandTotal, en.GrandTotal, "จำนวนเงินรวมทั้งสิ้น", "Grand total"},
		{"Notes", th.Notes, en.Notes, "หมายเหตุ", "Notes"},
		{"ReceivedBy", th.ReceivedBy, en.ReceivedBy, "ผู้รับเอกสาร", "Received by"},
		{"Authorized", th.Authorized, en.Authorized, "ผู้มีอำนาจลงนาม", "Authorized signature"},
		{"Void", th.Void, en.Void, "ยกเลิก", "VOID"},
		{"Original", th.Original, en.Original, "ต้นฉบับ", "Original"},
		{"Copy", th.Copy, en.Copy, "สำเนา", "Copy"},
	}
	for _, p := range pairs {
		if p.th != p.wantTH || p.en != p.wantEN {
			t.Errorf("%s: th %q en %q, want th %q en %q", p.name, p.th, p.en, p.wantTH, p.wantEN)
		}
	}
}

func TestBranchLabels(t *testing.T) {
	tests := []struct{ language, code, want string }{
		{"th", "00000", "สำนักงานใหญ่"},
		{"en", "00000", "Head Office"},
		{"th", "00001", "สาขาที่ 00001"},
		{"en", "00001", "Branch 00001"},
	}

	for _, tt := range tests {
		if got := actions.BranchLabel(tt.language, tt.code); got != tt.want {
			t.Errorf("BranchLabel(%s, %s) = %q, want %q", tt.language, tt.code, got, tt.want)
		}
	}
}

func TestPrintedNumbers(t *testing.T) {
	for amount, want := range map[string]string{"0": "0.00", "5": "5.00", "1234.5": "1,234.50", "1234567.891": "1,234,567.89", "999.995": "1,000.00"} {
		if got := actions.PrintMoney(numeric.MustParse(amount)); got != want {
			t.Errorf("PrintMoney(%s) = %q, want %q", amount, got, want)
		}
	}
	for quantity, want := range map[string]string{"2": "2", "2.00": "2", "1.50": "1.5", "0.25": "0.25", "1000.00": "1,000", "10": "10"} {
		if got := actions.PrintQuantity(numeric.MustParse(quantity)); got != want {
			t.Errorf("PrintQuantity(%s) = %q, want %q", quantity, got, want)
		}
	}
}

func TestAmountInWordsFollowsTheLanguage(t *testing.T) {
	total := numeric.MustParse("100.00")

	if got := actions.AmountInWords("th", total); got != "หนึ่งร้อยบาทถ้วน" {
		t.Errorf("Thai words = %q", got)
	}
	if got := actions.AmountInWords("en", total); got != "One Hundred Baht Only" {
		t.Errorf("English words = %q", got)
	}
}
