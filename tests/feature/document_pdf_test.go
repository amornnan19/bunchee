package feature_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const fakeChromeBin = "fake-chrome"

// chromeEnv points the app at a stand-in browser, whatever the machine's .env says.
func chromeEnv(bin string) laraveltest.Option {
	return laraveltest.Env(map[string]string{"CHROME_BIN": bin})
}

// fakeChrome stands in for the browser: it writes what write says where --print-to-pdf points, remembers that
// directory, and answers with the given result (a successful one when nil).
type fakeChrome struct {
	*processtest.Fake
	dir string
}

func newFakeChrome(client *laraveltest.Client, write func(path string) error, answer processtest.Answer) *fakeChrome {
	if answer == nil {
		answer = processtest.Result{}
	}

	chrome := &fakeChrome{}
	chrome.Fake = processtest.New(client).Respond(fakeChromeBin+" *", processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		for _, arg := range cmd.Args {
			if path, ok := strings.CutPrefix(arg, "--print-to-pdf="); ok {
				chrome.dir = filepath.Dir(path)
				if err := write(path); err != nil {
					panic(err)
				}
			}
		}

		return answer
	}))

	return chrome
}

func writePDF(path string) error {
	return os.WriteFile(path, []byte("%PDF-1.7 fake"), 0o600)
}

func writeNothing(string) error { return nil }

// printable is a document with one item loaded, as the PDF route loads it.
func printable(t *testing.T, client *laraveltest.Client, s shop, state func(*models.Document)) models.Document {
	t.Helper()

	doc := createDocument(client, s, state)
	doc.Items = itemsOf(t, client, doc)

	return doc
}

func party(name, taxID, branch string) db.JSON[models.Party] {
	return db.NewJSON(models.Party{Name: name, Address: "1 Test Road\nBangkok 10110", TaxID: taxID, BranchCode: branch})
}

func renderHTML(t *testing.T, client *laraveltest.Client, doc models.Document) string {
	t.Helper()

	html, err := actions.RenderDocumentHTML(client.Context(), doc)
	if err != nil {
		t.Fatal(err)
	}

	return string(html)
}

func assertContains(t *testing.T, html string, wants ...string) {
	t.Helper()

	for _, want := range wants {
		if !strings.Contains(html, want) {
			t.Errorf("the document does not contain %q", want)
		}
	}
}

func assertOmits(t *testing.T, html string, unwanted ...string) {
	t.Helper()

	for _, text := range unwanted {
		if strings.Contains(html, text) {
			t.Errorf("the document contains %q", text)
		}
	}
}

// element is the text from the first occurrence of start up to and including the next end after it, so that an
// assertion can be about one element and not about a substring that other figures also contain.
func element(t *testing.T, html, start, end string) string {
	t.Helper()

	from := strings.Index(html, start)
	if from < 0 {
		t.Fatalf("the document has no %q", start)
	}
	to := strings.Index(html[from:], end)
	if to < 0 {
		t.Fatalf("the document has no %q after %q", end, start)
	}

	return html[from : from+to+len(end)]
}

// withItems makes a document whose items are exactly the given ones, numbered from 1.
func withItems(t *testing.T, client *laraveltest.Client, s shop, state func(*models.Document), items ...models.DocumentItem) models.Document {
	t.Helper()

	states := []func(*models.Document){}
	if state != nil {
		states = append(states, state)
	}
	doc := client.Create(factories.Document.For("user", s.user).For("customer", s.customer), states...)
	for i, item := range items {
		client.Create(factories.DocumentItem.For("document", doc), func(m *models.DocumentItem) {
			m.Position = i + 1
			m.Description = item.Description
			m.Quantity = item.Quantity
			m.Unit = item.Unit
			m.UnitPrice = item.UnitPrice
			m.Amount = item.Amount
		})
	}
	doc.Items = itemsOf(t, client, doc)

	return doc
}

func item(description, unit, quantity, unitPrice, amount string) models.DocumentItem {
	return models.DocumentItem{
		Description: description,
		Quantity:    numeric.MustParse(quantity),
		Unit:        &unit,
		UnitPrice:   numeric.MustParse(unitPrice),
		Amount:      numeric.MustParse(amount),
	}
}

func TestTheOwnerDownloadsTheDocumentAsAPDF(t *testing.T) {
	client := tests.New(t, chromeEnv(fakeChromeBin))
	chrome := newFakeChrome(client, writePDF, nil)
	s := newShop(client, true)
	acting := client.ActingAs(&s.user).From("/documents")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", nil)).AssertRedirectContains("/documents/")
	doc := documentsOf(t, client, s.user)[0]

	acting.Get(fmt.Sprintf("/documents/%d/pdf", doc.ID)).
		AssertOK().
		AssertDownload("INV-" + period(client) + "-0001.pdf")

	chrome.AssertRanWhere(func(cmd *process.Command) bool {
		var output, input string
		for _, arg := range cmd.Args {
			if path, ok := strings.CutPrefix(arg, "--print-to-pdf="); ok {
				output = path
			}
			if strings.HasPrefix(arg, "file://") {
				input = arg
			}
		}

		return cmd.Program == fakeChromeBin &&
			cmd.Timeout == 20*time.Second &&
			strings.HasSuffix(output, "document.pdf") &&
			strings.HasPrefix(input, "file://") && strings.HasSuffix(input, "document.html") &&
			sameArg(cmd.Args, "--headless=new", "--no-pdf-header-footer")
	})
	assertGone(t, chrome.dir)
}

func sameArg(args []string, wants ...string) bool {
	for _, want := range wants {
		found := false
		for _, arg := range args {
			found = found || arg == want
		}
		if !found {
			return false
		}
	}

	return true
}

func assertGone(t *testing.T, dir string) {
	t.Helper()

	if dir == "" {
		t.Fatal("chrome never ran, so there is no temporary directory to check")
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the temporary directory %s was not removed (stat error: %v)", dir, err)
	}
}

func TestAVoidDocumentCanBeDownloadedToo(t *testing.T) {
	client := tests.New(t, chromeEnv(fakeChromeBin))
	newFakeChrome(client, writePDF, nil)
	s := newShop(client, false)
	doc := createDocument(client, s, withStatus(models.Invoice, models.StatusVoid))

	client.ActingAs(&s.user).Get(fmt.Sprintf("/documents/%d/pdf", doc.ID)).AssertOK().AssertDownload(doc.Number + ".pdf")
}

func TestAnotherUsersDocumentHasNoPDF(t *testing.T) {
	client := tests.New(t, chromeEnv(fakeChromeBin))
	chrome := newFakeChrome(client, writePDF, nil)
	owner := newShop(client, false)
	intruder := newShop(client, false)
	doc := createDocument(client, owner, nil)

	client.ActingAs(&intruder.user).Get(fmt.Sprintf("/documents/%d/pdf", doc.ID)).AssertNotFound()

	chrome.AssertNothingRan()
}

func TestWithoutChromeConfiguredThePDFIsUnavailable(t *testing.T) {
	client := tests.New(t, chromeEnv(""))
	chrome := newFakeChrome(client, writePDF, nil)
	s := newShop(client, false)
	doc := createDocument(client, s, nil)

	client.ActingAs(&s.user).Get(fmt.Sprintf("/documents/%d/pdf", doc.ID)).
		AssertServiceUnavailable().
		AssertSee("PDF is not configured")

	chrome.AssertNothingRan()
}

func TestAFailedPrintIsAServerErrorAndLeavesNothingBehind(t *testing.T) {
	cases := []struct {
		name   string
		write  func(string) error
		answer processtest.Answer
	}{
		{"non-zero exit", writePDF, processtest.Result{ExitCode: 1, ErrorOutput: "boom"}},
		{"timeout", writePDF, processtest.TimedOut(processtest.Result{})},
		{"no file", writeNothing, nil},
		{"empty file", func(path string) error { return os.WriteFile(path, nil, 0o600) }, nil},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := tests.New(t, chromeEnv(fakeChromeBin))
			chrome := newFakeChrome(client, tt.write, tt.answer)
			s := newShop(client, false)
			doc := createDocument(client, s, nil)

			client.ActingAs(&s.user).Get(fmt.Sprintf("/documents/%d/pdf", doc.ID)).AssertInternalServerError()

			assertGone(t, chrome.dir)
		})
	}
}

func TestAThaiVatReceiptIsRenderedWithItsTaxInvoiceTitleAndFigures(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, true)
	doc := withItems(t, client, s, func(d *models.Document) {
		d.Type = models.Receipt
		d.Language = "th"
		d.VATRegistered = true
		d.Subtotal = numeric.MustParse("1000.00")
		d.VATAmount = numeric.MustParse("70.00")
		d.Total = numeric.MustParse("1070.00")
		d.Seller = party("Seller Co.", "1234567890123", "00000")
		d.Buyer = db.NewJSON(models.Party{Name: "Buyer Ltd.", Address: "9 Buyer Street\nBuyer City 20000", TaxID: "0105500000001", BranchCode: "00002"})
	}, item("Item", "pcs", "1", "1000.00", "1000.00"))

	html := renderHTML(t, client, doc)

	assertContains(t, html,
		"ใบเสร็จรับเงิน/ใบกำกับภาษี",
		"1234567890123",
		"สำนักงานใหญ่",
		"หนึ่งพันเจ็ดสิบบาทถ้วน",
		"จำนวนเงินรวมทั้งสิ้น",
		"ผู้มีอำนาจลงนาม",
		"Sarabun",
	)
	assertContains(t, element(t, html, `<div class="vat">`, "</div>"), "<dt>ภาษีมูลค่าเพิ่ม 7%</dt><dd>70.00</dd>")
	assertContains(t, element(t, html, `<div class="grand">`, "</div>"), "<dd>1,070.00</dd>")
	assertContains(t, element(t, html, "<dt>รวมเป็นเงิน</dt>", "</div>"), "<dd>1,000.00</dd>")
	assertContains(t, element(t, html, "<h2>ลูกค้า</h2>", "</section>"),
		"Buyer Ltd.", "9 Buyer Street\nBuyer City 20000", "เลขประจำตัวผู้เสียภาษี 0105500000001", "สาขาที่ 00002")
	assertContains(t, html,
		`<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; font-src data:">`,
		`@bottom-left { content: "ใบเสร็จรับเงิน\2fใบกำกับภาษี `+doc.Number+`"`,
		`@bottom-right { content: counter(page) " / " counter(pages)`,
		"margin: 15mm 15mm 18mm",
	)
	assertOmits(t, html, `class="watermark"`)
}

func TestAPartyWithoutATaxIDPrintsNoBranch(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	doc := printable(t, client, s, func(d *models.Document) {
		d.Seller = party("Seller Co.", "", "00000")
		d.Buyer = party("Buyer Ltd.", "", "00001")
	})
	withTaxID := printable(t, client, s, func(d *models.Document) {
		d.Seller = party("Seller Co.", "1234567890123", "00000")
		d.Buyer = party("Buyer Ltd.", "0105500000001", "00001")
	})

	assertOmits(t, renderHTML(t, client, doc), "สำนักงานใหญ่", "สาขาที่")
	assertContains(t, renderHTML(t, client, withTaxID), "สำนักงานใหญ่", "สาขาที่ 00001")
}

func TestEveryItemRowIsPrintedWithItsOwnFigures(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	doc := withItems(t, client, s, nil,
		item("Alpha design", "box", "2.50", "1234.50", "3086.25"),
		item("Beta hosting", "year", "1000", "7.00", "7000.00"),
	)

	html := renderHTML(t, client, doc)

	assertContains(t, html,
		`<td class="pos">1</td>`, `<td class="multiline">Alpha design</td>`, `<td class="num">2.5</td>`, "<td>box</td>", `<td class="num">1,234.50</td>`, `<td class="num">3,086.25</td>`,
		`<td class="pos">2</td>`, `<td class="multiline">Beta hosting</td>`, `<td class="num">1,000</td>`, "<td>year</td>", `<td class="num">7.00</td>`, `<td class="num">7,000.00</td>`,
	)
}

func TestThePDFHoldsOnlyTheItemsOfItsOwnDocument(t *testing.T) {
	client := tests.New(t, chromeEnv(fakeChromeBin))
	s := newShop(client, false)
	mine := withItems(t, client, s, nil, item("Mine only item", "pcs", "1", "10.00", "10.00"))
	withItems(t, client, s, nil, item("Someone elses item", "pcs", "1", "20.00", "20.00"))

	var html []byte
	chrome := newFakeChrome(client, func(path string) error {
		var err error
		html, err = os.ReadFile(filepath.Join(filepath.Dir(path), "document.html"))
		if err != nil {
			return err
		}

		return writePDF(path)
	}, nil)

	client.ActingAs(&s.user).Get(fmt.Sprintf("/documents/%d/pdf", mine.ID)).AssertOK()

	chrome.AssertRanWhere(func(*process.Command) bool { return true })
	assertContains(t, string(html), "Mine only item")
	assertOmits(t, string(html), "Someone elses item")
}

func TestAGuestIsSentToTheLoginPageInsteadOfAPDF(t *testing.T) {
	client := tests.New(t, chromeEnv(fakeChromeBin))
	chrome := newFakeChrome(client, writePDF, nil)

	client.WithoutRedirects().Get("/documents/1/pdf").AssertRedirect("/login")

	chrome.AssertNothingRan()
}

func TestThePDFRouteIsThrottled(t *testing.T) {
	client := tests.New(t, chromeEnv(fakeChromeBin))
	newFakeChrome(client, writePDF, nil)
	s := newShop(client, false)
	doc := createDocument(client, s, nil)
	acting := client.ActingAs(&s.user)

	for range 30 {
		acting.Get(fmt.Sprintf("/documents/%d/pdf", doc.ID)).AssertOK()
	}

	acting.Get(fmt.Sprintf("/documents/%d/pdf", doc.ID)).AssertTooManyRequests()
}

func TestAnEnglishInvoiceIsRenderedInEnglish(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	doc := printable(t, client, s, func(d *models.Document) {
		d.Type = models.Invoice
		d.Language = "en"
		d.Total = numeric.MustParse("1234.50")
		d.Seller = party("Seller Co.", "1234567890123", "00001")
		d.Notes = new("Pay within 7 days")
	})

	html := renderHTML(t, client, doc)

	assertContains(t, html,
		"Billing Note / Invoice", "Grand total", "Subtotal", "Branch 00001", "Tax ID 1234567890123",
		"One Thousand Two Hundred Thirty-Four Baht and Fifty Satang",
		"Notes", "Pay within 7 days", "Authorized signature", `lang="en"`,
	)
	assertOmits(t, html, "ใบแจ้งหนี้", "จำนวนเงินรวมทั้งสิ้น", "VAT")
}

func TestTheIssueDateIsWrittenInTheLanguageOfTheDocument(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	issued := date.Of(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC))
	th := printable(t, client, s, func(d *models.Document) {
		d.Language = "th"
		d.IssueDate = issued
	})
	en := printable(t, client, s, func(d *models.Document) {
		d.Language = "en"
		d.IssueDate = issued
	})

	assertContains(t, renderHTML(t, client, th), "<dt>วันที่</dt><dd>5 ธันวาคม 2569</dd>")
	assertContains(t, renderHTML(t, client, en), "<dt>Date</dt><dd>5 December 2026</dd>")
}

func TestANonVatReceiptHasNoVatRow(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	doc := printable(t, client, s, func(d *models.Document) {
		d.Type = models.Receipt
		d.Language = "th"
		d.VATRegistered = false
	})

	html := renderHTML(t, client, doc)

	assertContains(t, html, "ใบเสร็จรับเงิน", "รวมเป็นเงิน")
	assertOmits(t, html, "ภาษีมูลค่าเพิ่ม", "ใบกำกับภาษี")
}

func TestAVoidDocumentIsStampedWithTheWatermark(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	th := printable(t, client, s, withStatus(models.Quotation, models.StatusVoid))
	en := printable(t, client, s, func(d *models.Document) {
		d.Type = models.Quotation
		d.Status = models.StatusVoid
		d.Language = "en"
	})
	open := printable(t, client, s, withStatus(models.Quotation, models.StatusOpen))

	assertContains(t, renderHTML(t, client, th), `<div class="watermark">ยกเลิก</div>`)
	assertContains(t, renderHTML(t, client, en), `<div class="watermark">VOID</div>`)
	assertOmits(t, renderHTML(t, client, open), `class="watermark"`)
}

func TestAQuotationLabelsItsDateAsValidUntil(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	due := today(client).AddDays(30)
	quotation := printable(t, client, s, func(d *models.Document) {
		d.Type = models.Quotation
		d.DueDate = &due
	})
	invoice := printable(t, client, s, func(d *models.Document) {
		d.Type = models.Invoice
		d.DueDate = &due
	})

	assertContains(t, renderHTML(t, client, quotation), "ยืนราคาถึง", actions.PrintDate("th", due))
	assertOmits(t, renderHTML(t, client, quotation), "ครบกำหนด")
	assertContains(t, renderHTML(t, client, invoice), "ครบกำหนด")
}

func TestAReceiptHasNoDueDateRow(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	due := today(client).AddDays(30)
	for language, label := range map[string]string{"th": "ครบกำหนด", "en": "Due date"} {
		receipt := printable(t, client, s, func(d *models.Document) {
			d.Type = models.Receipt
			d.Language = language
			d.DueDate = &due
		})

		assertOmits(t, renderHTML(t, client, receipt), label, actions.PrintDate(language, due))
	}
}

// labelOf is how the copy label appears as an element, which the footers' text does not match.
func labelOf(label string) string {
	return `<span class="copy-label">` + label + `</span>`
}

func TestAReceiptPrintsAnOriginalAndACopyFromOneBlock(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, true)
	thai := withItems(t, client, s, func(d *models.Document) {
		d.Type = models.Receipt
		d.VATRegistered = true
	}, item("Row one", "pcs", "1", "10.00", "10.00"), item("Row two", "pcs", "1", "20.00", "20.00"))
	english := printable(t, client, s, func(d *models.Document) {
		d.Type = models.Receipt
		d.Language = "en"
	})

	html := renderHTML(t, client, thai)
	for text, want := range map[string]int{
		labelOf("ต้นฉบับ"): 1, labelOf("สำเนา"): 1, "Row one": 2, "Row two": 2, "ใบเสร็จรับเงิน/ใบกำกับภาษี</h1>": 2,
	} {
		if got := strings.Count(html, text); got != want {
			t.Errorf("%q appears %d times, want %d", text, got, want)
		}
	}
	// Each copy's footer names the copy; the CSS escapes the slash of the title.
	assertContains(t, html,
		`content: "ใบเสร็จรับเงิน\2fใบกำกับภาษี `+thai.Number+` · ต้นฉบับ"`,
		`content: "ใบเสร็จรับเงิน\2fใบกำกับภาษี `+thai.Number+` · สำเนา"`,
		"@bottom-right { content: none; }")

	html = renderHTML(t, client, english)
	assertContains(t, html, labelOf("Original"), labelOf("Copy"))
	assertOmits(t, html, "ต้นฉบับ", "สำเนา")
}

func TestAQuotationAndAnInvoiceArePrintedOnceWithoutALabel(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	for _, typ := range []models.DocumentType{models.Quotation, models.Invoice} {
		for _, language := range []string{"th", "en"} {
			doc := printable(t, client, s, func(d *models.Document) {
				d.Type = typ
				d.Language = language
			})

			html := renderHTML(t, client, doc)

			assertOmits(t, html, `class="copy-label"`, "ต้นฉบับ", "สำเนา", "Original")
			if got := strings.Count(html, `class="items"`); got != 1 {
				t.Errorf("%s %s: the items table appears %d times", typ, language, got)
			}
		}
	}
}

func TestAVoidReceiptHasOneFixedWatermarkThatRepeatsOnEveryPage(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	receipt := printable(t, client, s, withStatus(models.Receipt, models.StatusVoid))

	html := renderHTML(t, client, receipt)

	if got := strings.Count(html, `<div class="watermark">ยกเลิก</div>`); got != 1 {
		t.Errorf("the watermark appears %d times", got)
	}
	assertContains(t, html, "position: fixed")
}

func TestThePrintedDocumentComesFromItsOwnSnapshot(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	doc := printable(t, client, s, func(d *models.Document) {
		d.Seller = party("Seller At Issue", "", "")
		d.Buyer = party("Buyer At Issue", "", "")
	})
	if err := model.Update(client.Context(), &s.business, db.Values{"name": "Renamed Seller"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &s.customer, db.Values{"name": "Renamed Buyer"}); err != nil {
		t.Fatal(err)
	}

	html := renderHTML(t, client, doc)

	assertContains(t, html, "Seller At Issue", "Buyer At Issue")
	assertOmits(t, html, "Renamed")
}

func TestPartyItemAndNoteTextIsEscaped(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	doc := withItems(t, client, s, func(d *models.Document) {
		d.Buyer = party("<script>alert(1)</script>", "", "")
		d.Notes = new("<b>note</b>")
	}, item("<img src=x onerror=alert(2)>", "<u>pcs</u>", "1", "10.00", "10.00"))

	html := renderHTML(t, client, doc)

	assertOmits(t, html, "<script>alert(1)</script>", "<img src=x", "<b>note</b>", "<u>pcs</u>")
	assertContains(t, html, "&lt;script&gt;", "&lt;img src=x onerror=alert(2)&gt;", "&lt;u&gt;pcs&lt;/u&gt;", "&lt;b&gt;note&lt;/b&gt;")
}

func TestARealChromePrintsAPDF(t *testing.T) {
	bin := os.Getenv("CHROME_BIN")
	if bin == "" {
		t.Skip("CHROME_BIN is not set")
	}

	client := tests.New(t, chromeEnv(bin))
	s := newShop(client, true)
	doc := createDocument(client, s, func(d *models.Document) {
		d.Type = models.Receipt
		d.VATRegistered = true
		d.Total = numeric.MustParse("1070.00")
	})

	res := client.ActingAs(&s.user).Get(fmt.Sprintf("/documents/%d/pdf", doc.ID))

	res.AssertOK().AssertDownload(doc.Number + ".pdf")
	if !strings.HasPrefix(res.Body, "%PDF-") {
		t.Fatalf("the download does not start with %%PDF-: %.40q", res.Body)
	}
	if !strings.Contains(res.Body, "Sarabun") {
		t.Error("the PDF does not embed Sarabun, so Thai text fell back to another font")
	}
	if pages := len(pagePattern.FindAllString(res.Body, -1)); pages != 2 {
		t.Errorf("the receipt PDF has %d pages, want 2 (original and copy)", pages)
	}
}

var pagePattern = regexp.MustCompile(`/Type\s*/Page[^s]`)
