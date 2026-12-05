package feature_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"app/actions"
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
	doc := printable(t, client, s, func(d *models.Document) {
		d.Type = models.Receipt
		d.Language = "th"
		d.VATRegistered = true
		d.Subtotal = numeric.MustParse("1000.00")
		d.VATAmount = numeric.MustParse("70.00")
		d.Total = numeric.MustParse("1070.00")
		d.Seller = party("Seller Co.", "1234567890123", "00000")
		d.Buyer = party("Buyer Ltd.", "", "")
	})

	html := renderHTML(t, client, doc)

	assertContains(t, html,
		"ใบเสร็จรับเงิน/ใบกำกับภาษี",
		"1234567890123",
		"สำนักงานใหญ่",
		"ภาษีมูลค่าเพิ่ม 7%",
		"70.00",
		"1,070.00",
		"หนึ่งพันเจ็ดสิบบาทถ้วน",
		"จำนวนเงินรวมทั้งสิ้น",
		"ผู้มีอำนาจลงนาม",
		"Sarabun",
	)
	assertOmits(t, html, `class="watermark"`)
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
		"Invoice", "Grand total", "Subtotal", "Branch 00001", "Tax ID 1234567890123",
		"One Thousand Two Hundred Thirty-Four Baht and Fifty Satang",
		"Notes", "Pay within 7 days", "Authorized signature", `lang="en"`,
	)
	assertOmits(t, html, "ใบแจ้งหนี้", "จำนวนเงินรวมทั้งสิ้น", "VAT")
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

func TestPartyAndItemTextIsEscaped(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	doc := printable(t, client, s, func(d *models.Document) {
		d.Buyer = party("<script>alert(1)</script>", "", "")
	})

	html := renderHTML(t, client, doc)

	assertOmits(t, html, "<script>alert(1)</script>")
	assertContains(t, html, "&lt;script&gt;")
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
}
