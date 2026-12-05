package actions

import (
	"context"
	"encoding/base64"
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"sync"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/view"

	"app/models"
	"app/money"
	"app/resources"
)

// PrintLabels is every fixed word of a printed document in one language.
type PrintLabels struct {
	Number     string
	Date       string
	DueDate    string
	ValidUntil string
	Seller     string
	Customer   string
	TaxID      string
	Position   string
	Item       string
	Quantity   string
	Unit       string
	UnitPrice  string
	Amount     string
	Subtotal   string
	VAT        string
	GrandTotal string
	Notes      string
	ReceivedBy string
	Authorized string
	Void       string
	HeadOffice string
	Branch     string
	Original   string
	Copy       string
}

var thaiLabels = PrintLabels{
	Number:     "เลขที่",
	Date:       "วันที่",
	DueDate:    "ครบกำหนด",
	ValidUntil: "ยืนราคาถึง",
	Seller:     "ผู้ขาย",
	Customer:   "ลูกค้า",
	TaxID:      "เลขประจำตัวผู้เสียภาษี",
	Position:   "ลำดับ",
	Item:       "รายการ",
	Quantity:   "จำนวน",
	Unit:       "หน่วย",
	UnitPrice:  "ราคาต่อหน่วย",
	Amount:     "จำนวนเงิน",
	Subtotal:   "รวมเป็นเงิน",
	VAT:        "ภาษีมูลค่าเพิ่ม",
	GrandTotal: "จำนวนเงินรวมทั้งสิ้น",
	Notes:      "หมายเหตุ",
	ReceivedBy: "ผู้รับเอกสาร",
	Authorized: "ผู้มีอำนาจลงนาม",
	Void:       "ยกเลิก",
	HeadOffice: "สำนักงานใหญ่",
	Branch:     "สาขาที่",
	Original:   "ต้นฉบับ",
	Copy:       "สำเนา",
}

var englishLabels = PrintLabels{
	Number:     "No.",
	Date:       "Date",
	DueDate:    "Due date",
	ValidUntil: "Valid until",
	Seller:     "Seller",
	Customer:   "Customer",
	TaxID:      "Tax ID",
	Position:   "#",
	Item:       "Description",
	Quantity:   "Qty",
	Unit:       "Unit",
	UnitPrice:  "Unit price",
	Amount:     "Amount",
	Subtotal:   "Subtotal",
	VAT:        "VAT",
	GrandTotal: "Grand total",
	Notes:      "Notes",
	ReceivedBy: "Received by",
	Authorized: "Authorized signature",
	Void:       "VOID",
	HeadOffice: "Head Office",
	Branch:     "Branch",
	Original:   "Original",
	Copy:       "Copy",
}

// LabelsFor returns the labels of a document language; anything but "en" is Thai.
func LabelsFor(language string) PrintLabels {
	if language == "en" {
		return englishLabels
	}

	return thaiLabels
}

var titles = map[string]map[models.DocumentType]string{
	"th": {models.Quotation: "ใบเสนอราคา", models.Invoice: "ใบวางบิล/ใบแจ้งหนี้", models.Receipt: "ใบเสร็จรับเงิน"},
	"en": {models.Quotation: "Quotation", models.Invoice: "Billing Note / Invoice", models.Receipt: "Receipt"},
}

// DocumentTitle is the heading of a printed document. A receipt of a VAT-registered business is also the tax
// invoice, which is taken from the document's own flag and not from the live business.
func DocumentTitle(doc models.Document) string {
	language := "th"
	if doc.Language == "en" {
		language = "en"
	}

	if doc.Type == models.Receipt && doc.VATRegistered {
		if language == "en" {
			return "Receipt / Tax Invoice"
		}

		return "ใบเสร็จรับเงิน/ใบกำกับภาษี"
	}

	return titles[language][doc.Type]
}

var thaiMonths = [...]string{
	"มกราคม", "กุมภาพันธ์", "มีนาคม", "เมษายน", "พฤษภาคม", "มิถุนายน",
	"กรกฎาคม", "สิงหาคม", "กันยายน", "ตุลาคม", "พฤศจิกายน", "ธันวาคม",
}

// PrintDate writes a date for a document: `5 ธันวาคม 2569` in Thai (Buddhist year), `5 December 2026` in English.
func PrintDate(language string, d date.Date) string {
	if d.IsZero() {
		return ""
	}

	if language == "en" {
		return d.Format("2 January 2006")
	}

	year, _ := strconv.Atoi(d.Format("2006"))
	month, _ := strconv.Atoi(d.Format("1"))

	return fmt.Sprintf("%s %s %d", d.Format("2"), thaiMonths[month-1], year+543)
}

// BranchLabel names a branch code: the head office for `00000`, otherwise `สาขาที่ 00001` / `Branch 00001`.
func BranchLabel(language, code string) string {
	labels := LabelsFor(language)
	if code == "00000" {
		return labels.HeadOffice
	}

	return labels.Branch + " " + code
}

// PrintMoney writes an amount with two decimals and thousands separators: `1,234.50`.
func PrintMoney(amount numeric.Decimal) string {
	return group(amount.Round(2).String())
}

// PrintQuantity writes a quantity without trailing zeros: `2`, `1.5`, `1,000`.
func PrintQuantity(quantity numeric.Decimal) string {
	text := quantity.String()
	if strings.Contains(text, ".") {
		text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	}

	return group(text)
}

// group puts commas into the whole part of a plain decimal string.
func group(text string) string {
	whole, fraction, hasFraction := strings.Cut(text, ".")
	sign := ""
	if strings.HasPrefix(whole, "-") {
		sign, whole = "-", whole[1:]
	}

	var grouped strings.Builder
	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}

	if hasFraction {
		return sign + grouped.String() + "." + fraction
	}

	return sign + grouped.String()
}

// AmountInWords writes a document total in the document's language.
func AmountInWords(language string, total numeric.Decimal) string {
	if language == "en" {
		return money.EnglishText(total)
	}

	return money.BahtText(total)
}

// PrintParty is a seller or buyer ready to print.
type PrintParty struct {
	Name    string
	Address string
	TaxID   string
	Branch  string
	Phone   string
	Email   string
}

type PrintItem struct {
	Position    int
	Description string
	Quantity    string
	Unit        string
	UnitPrice   string
	Amount      string
}

// PrintCopy is one printing of a document on its own pages. A receipt is printed twice, so its copies are named
// and labelled; every other document has a single unnamed copy.
type PrintCopy struct {
	// Page names the CSS page of the copy, which carries its footer. It is empty for an unlabelled copy.
	Page  string
	Label string
}

// PrintDocument is everything the PDF view reads. It is built from the document's own row and items only.
type PrintDocument struct {
	Language  string
	Title     string
	Labels    PrintLabels
	FontCSS   template.CSS
	Number    string
	IssueDate string
	DueLabel  string
	DueDate   string
	Void      bool
	Copies    []PrintCopy
	// OriginalFooter and CopyFooter are the left footers of a receipt's two copies, empty for other documents.
	OriginalFooter string
	CopyFooter     string
	Seller         PrintParty
	Buyer          PrintParty
	Items          []PrintItem
	Subtotal       string
	ShowVAT        bool
	VATLabel       string
	VATAmount      string
	Total          string
	Words          string
	Notes          string
}

func printParty(language string, labels PrintLabels, party models.Party) PrintParty {
	result := PrintParty{Name: party.Name, Address: party.Address, Phone: party.Phone, Email: party.Email}
	if party.TaxID != "" {
		result.TaxID = labels.TaxID + " " + party.TaxID
	}
	if party.TaxID != "" && party.BranchCode != "" {
		result.Branch = BranchLabel(language, party.BranchCode)
	}

	return result
}

// NewPrintDocument lays out a document, with its items loaded, for printing.
func NewPrintDocument(doc models.Document) PrintDocument {
	language := "th"
	if doc.Language == "en" {
		language = "en"
	}
	labels := LabelsFor(language)

	dueLabel := labels.DueDate
	if doc.Type == models.Quotation {
		dueLabel = labels.ValidUntil
	}
	var due string
	if doc.DueDate != nil && doc.Type != models.Receipt {
		due = PrintDate(language, *doc.DueDate)
	}

	items := make([]PrintItem, len(doc.Items))
	for i, item := range doc.Items {
		items[i] = PrintItem{
			Position:    item.Position,
			Description: item.Description,
			Quantity:    PrintQuantity(item.Quantity),
			UnitPrice:   PrintMoney(item.UnitPrice),
			Amount:      PrintMoney(item.Amount),
		}
		if item.Unit != nil {
			items[i].Unit = *item.Unit
		}
	}

	copies := []PrintCopy{{}}
	if doc.Type == models.Receipt {
		copies = []PrintCopy{{Page: "original", Label: labels.Original}, {Page: "copy", Label: labels.Copy}}
	}

	var originalFooter, copyFooter string
	if doc.Type == models.Receipt {
		footer := DocumentTitle(doc) + " " + doc.Number + " · "
		originalFooter, copyFooter = footer+labels.Original, footer+labels.Copy
	}

	print := PrintDocument{
		Language:       language,
		Title:          DocumentTitle(doc),
		Labels:         labels,
		FontCSS:        fontCSS(),
		Number:         doc.Number,
		IssueDate:      PrintDate(language, doc.IssueDate),
		DueLabel:       dueLabel,
		DueDate:        due,
		Void:           doc.Status == models.StatusVoid,
		Copies:         copies,
		OriginalFooter: originalFooter,
		CopyFooter:     copyFooter,
		Seller:         printParty(language, labels, doc.Seller.V),
		Buyer:          printParty(language, labels, doc.Buyer.V),
		Items:          items,
		Subtotal:       PrintMoney(doc.Subtotal),
		ShowVAT:        doc.VATRegistered,
		VATLabel:       labels.VAT + " " + PrintQuantity(doc.VATRate) + "%",
		VATAmount:      PrintMoney(doc.VATAmount),
		Total:          PrintMoney(doc.Total),
		Words:          AmountInWords(language, doc.Total),
	}
	if doc.Notes != nil {
		print.Notes = *doc.Notes
	}

	return print
}

// RenderDocumentHTML renders the standalone HTML that the PDF is printed from.
func RenderDocumentHTML(ctx context.Context, doc models.Document) ([]byte, error) {
	return view.Render(ctx, "documents.pdf", NewPrintDocument(doc))
}

// fontRanges maps each embedded Sarabun subset to the characters it covers, so that Thai marks and Latin text each
// load from their own file.
var fontRanges = map[string]string{
	"thai":  "U+02D7,U+0303,U+0331,U+0E01-0E5B,U+200C-200D,U+25CC",
	"latin": "U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD",
}

// fontCSS is the @font-face rules with the Sarabun files inlined as base64, so that Chrome needs nothing but the
// HTML file. It is built once.
var fontCSS = sync.OnceValue(func() template.CSS {
	var css strings.Builder
	for _, subset := range []string{"thai", "latin"} {
		for _, weight := range []string{"400", "700"} {
			file, err := resources.Fonts.ReadFile(fmt.Sprintf("fonts/sarabun-%s-%s-normal.woff2", subset, weight))
			if err != nil {
				panic(err)
			}

			fmt.Fprintf(&css,
				"@font-face{font-family:'Sarabun';font-style:normal;font-weight:%s;src:url(data:font/woff2;base64,%s) format('woff2');unicode-range:%s;}\n",
				weight, base64.StdEncoding.EncodeToString(file), fontRanges[subset])
		}
	}

	return template.CSS(css.String())
})
