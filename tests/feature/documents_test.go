package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const (
	notEditable   = "แก้ไขไม่ได้ เอกสารนี้ปิดหรือยกเลิกแล้ว"
	notConvertibl = "ออกเอกสารต่อไม่ได้ เอกสารนี้ปิดหรือยกเลิกแล้ว"
	notVoidable   = "ยกเลิกไม่ได้ เอกสารนี้ถูกนำไปออกเอกสารต่อแล้ว"
)

// shop is a user with a business and one customer.
type shop struct {
	user     models.User
	business models.Business
	customer models.Customer
}

func newShop(client *laraveltest.Client, vat bool) shop {
	user := client.Create(factories.User)

	return shop{
		user: user,
		business: client.Create(factories.Business.For("user", user), func(b *models.Business) {
			b.Name = "Seller Co."
			b.VATRegistered = vat
		}),
		customer: client.Create(factories.Customer.For("user", user), func(c *models.Customer) {
			c.Name = "Buyer Ltd."
			c.TaxID = new("0105500000001")
		}),
	}
}

func today(client *laraveltest.Client) date.Date {
	return actions.Today(client.Context())
}

func documentForm(client *laraveltest.Client, customerID int64, typ string, overrides map[string]string) url.Values {
	form := url.Values{
		"type":                  {typ},
		"customer_id":           {fmt.Sprint(customerID)},
		"issue_date":            {today(client).String()},
		"language":              {"th"},
		"items[0][description]": {"Web design"},
		"items[0][quantity]":    {"2"},
		"items[0][unit]":        {"job"},
		"items[0][unit_price]":  {"99.99"},
	}
	for key, value := range overrides {
		form.Set(key, value)
	}

	return form
}

func documentsOf(t *testing.T, client *laraveltest.Client, user models.User) []models.Document {
	t.Helper()

	docs, err := model.Query[models.Document]().WhereEq("user_id", user.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return docs
}

func itemsOf(t *testing.T, client *laraveltest.Client, doc models.Document) []models.DocumentItem {
	t.Helper()

	items, err := model.Query[models.DocumentItem]().WhereEq("document_id", doc.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return items
}

func reload(t *testing.T, client *laraveltest.Client, doc models.Document) models.Document {
	t.Helper()

	fresh, err := model.Find[models.Document](client.Context(), doc.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func period(client *laraveltest.Client) string {
	return today(client).Format("200601")
}

func createDocument(client *laraveltest.Client, s shop, state func(*models.Document)) models.Document {
	states := []func(*models.Document){}
	if state != nil {
		states = append(states, state)
	}
	doc := client.Create(factories.Document.For("user", s.user).For("customer", s.customer), states...)
	client.Create(factories.DocumentItem.For("document", doc))

	return doc
}

func withStatus(typ models.DocumentType, status models.DocumentStatus) func(*models.Document) {
	return func(d *models.Document) {
		d.Type = typ
		d.Status = status
	}
}

func TestGuestsCannotReachDocuments(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/documents").AssertRedirect("/login")
	client.WithoutRedirects().Post("/documents", url.Values{}).AssertRedirect("/login")
	client.WithoutRedirects().Post("/documents/1/conversion", url.Values{}).AssertRedirect("/login")
	client.WithoutRedirects().Post("/documents/1/void", url.Values{}).AssertRedirect("/login")
	client.AssertDatabaseEmpty("documents")
}

func TestStoringAQuotationForANonVatBusiness(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)

	client.ActingAs(&s.user).From("/documents/create").
		Post("/documents", documentForm(client, s.customer.ID, "quotation", map[string]string{"notes": "Thanks"})).
		AssertRedirectContains("/documents/").
		AssertSessionHas("status", "สร้างเอกสารแล้ว")

	docs := documentsOf(t, client, s.user)
	if len(docs) != 1 {
		t.Fatalf("got %d documents, want 1", len(docs))
	}
	doc := docs[0]

	client.AssertDatabaseHas("documents", db.Values{
		"id":             doc.ID,
		"type":           "quotation",
		"status":         "open",
		"number":         "QT-" + period(client) + "-0001",
		"customer_id":    s.customer.ID,
		"vat_registered": false,
		"subtotal":       "199.98",
		"vat_amount":     "0.00",
		"total":          "199.98",
		"language":       "th",
		"notes":          "Thanks",
		"due_date":       nil,
	})
	if doc.Seller.V.Name != "Seller Co." || doc.Buyer.V.Name != "Buyer Ltd." || doc.Buyer.V.TaxID != "0105500000001" {
		t.Errorf("snapshots are %+v and %+v", doc.Seller.V, doc.Buyer.V)
	}
	if doc.Seller.V.TaxID != "" || doc.Buyer.V.Address != "" {
		t.Errorf("a missing tax id or address should snapshot as empty: %+v %+v", doc.Seller.V, doc.Buyer.V)
	}

	items := itemsOf(t, client, doc)
	if len(items) != 1 || items[0].Position != 1 || items[0].Amount.String() != "199.98" || items[0].Quantity.String() != "2.00" {
		t.Errorf("items are %+v", items)
	}
}

func TestStoringInvoicesForAVatBusinessNumbersThemPerUserTypeAndMonth(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, true)
	other := newShop(client, false)
	acting := client.ActingAs(&s.user).From("/documents/create")

	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", nil)).AssertRedirectContains("/documents/")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", nil)).AssertRedirectContains("/documents/")
	acting.Post("/documents", documentForm(client, s.customer.ID, "quotation", nil)).AssertRedirectContains("/documents/")
	client.ActingAs(&other.user).From("/documents/create").
		Post("/documents", documentForm(client, other.customer.ID, "invoice", nil)).AssertRedirectContains("/documents/")

	p := period(client)
	client.AssertDatabaseHas("documents", db.Values{
		"user_id": s.user.ID, "number": "INV-" + p + "-0001",
		"vat_registered": true, "vat_rate": "7.00", "subtotal": "199.98", "vat_amount": "14.00", "total": "213.98",
	})
	client.AssertDatabaseHas("documents", db.Values{"user_id": s.user.ID, "number": "INV-" + p + "-0002"})
	client.AssertDatabaseHas("documents", db.Values{"user_id": s.user.ID, "number": "QT-" + p + "-0001"})
	client.AssertDatabaseHas("documents", db.Values{"user_id": other.user.ID, "number": "INV-" + p + "-0001"})
	client.AssertDatabaseCount("documents", 4)
}

func TestTheNumberFollowsTheIssueDateMonth(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)

	client.ActingAs(&s.user).From("/documents/create").
		Post("/documents", documentForm(client, s.customer.ID, "receipt", map[string]string{"issue_date": "2026-01-31"})).
		AssertRedirectContains("/documents/")

	client.AssertDatabaseHas("documents", db.Values{"user_id": s.user.ID, "number": "RE-202601-0001"})
}

func TestAmountsFromTheClientAreIgnored(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, true)

	client.ActingAs(&s.user).From("/documents/create").
		Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{
			"subtotal":         "1.00",
			"vat_amount":       "1.00",
			"total":            "1.00",
			"vat_registered":   "0",
			"items[0][amount]": "1.00",
		})).
		AssertRedirectContains("/documents/")

	doc := documentsOf(t, client, s.user)[0]
	if doc.Subtotal.String() != "199.98" || doc.VATAmount.String() != "14.00" || doc.Total.String() != "213.98" || !doc.VATRegistered {
		t.Errorf("stored %s / %s / %s, vat registered %v", doc.Subtotal, doc.VATAmount, doc.Total, doc.VATRegistered)
	}
	if amount := itemsOf(t, client, doc)[0].Amount.String(); amount != "199.98" {
		t.Errorf("item amount is %s", amount)
	}
}

func TestStoringWithoutABusinessRedirectsToTheBusinessForm(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user))
	acting := client.ActingAs(&user).From("/documents")

	acting.Post("/documents", documentForm(client, customer.ID, "invoice", nil)).
		AssertRedirect("/business/edit").
		AssertSessionHas("error", "กรอกข้อมูลกิจการก่อนสร้างเอกสาร")
	acting.Get("/documents/create").
		AssertRedirect("/business/edit").
		AssertSessionHas("error", "กรอกข้อมูลกิจการก่อนสร้างเอกสาร")

	client.AssertDatabaseEmpty("documents")
	client.AssertDatabaseEmpty("document_sequences")
}

func TestTheCreateFormCarriesTheBusinessVatFlag(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, true)

	client.ActingAs(&s.user).Get("/documents/create?type=invoice").
		AssertOK().
		AssertInertia("Documents/Create").
		AssertProp("type", "invoice").
		AssertProp("business.vat_registered", true).
		AssertProp("customers.0.name", "Buyer Ltd.")
	client.ActingAs(&s.user).Get("/documents/create?type=bogus").
		AssertInertia("Documents/Create").
		AssertProp("type", "quotation")
}

func TestAnotherUsersCustomerIsInvalid(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	other := newShop(client, false)

	client.ActingAs(&s.user).From("/documents/create").
		Post("/documents", documentForm(client, other.customer.ID, "invoice", nil)).
		AssertRedirectBackWithErrors("customer_id")

	client.AssertDatabaseEmpty("documents")
}

func TestInvalidItemsAreRejectedOnTheRightKeys(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	acting := client.ActingAs(&s.user).From("/documents/create")

	noItems := documentForm(client, s.customer.ID, "invoice", nil)
	for key := range noItems {
		if len(key) > 5 && key[:5] == "items" {
			noItems.Del(key)
		}
	}
	acting.Post("/documents", noItems).AssertRedirectBackWithErrors("items")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{"items[0][quantity]": "0"})).
		AssertRedirectBackWithErrors("items.0.quantity")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{"items[0][unit_price]": "1.005"})).
		AssertRedirectBackWithErrors("items.0.unit_price")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{"items[0][unit_price]": "-1"})).
		AssertRedirectBackWithErrors("items.0.unit_price")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{"items[0][description]": ""})).
		AssertRedirectBackWithErrors("items.0.description")

	client.AssertDatabaseEmpty("documents")
	client.AssertDatabaseEmpty("document_sequences")
}

func TestInvalidHeaderFieldsAreRejected(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	acting := client.ActingAs(&s.user).From("/documents/create")

	acting.Post("/documents", documentForm(client, s.customer.ID, "bogus", nil)).AssertRedirectBackWithErrors("type")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{"language": "fr"})).
		AssertRedirectBackWithErrors("language")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{"issue_date": "nope"})).
		AssertRedirectBackWithErrors("issue_date")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{
		"issue_date": "2026-05-10", "due_date": "2026-05-09",
	})).AssertRedirectBackWithErrors("due_date")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{
		"items[0][quantity]": "9999999", "items[0][unit_price]": "999999999", "items[1][description]": "More",
		"items[1][quantity]": "9999999", "items[1][unit_price]": "999999999",
	})).AssertRedirectBackWithErrors("items")

	client.AssertDatabaseEmpty("documents")
}

func TestSnapshotsDoNotFollowTheBusinessOrTheCustomer(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	acting := client.ActingAs(&s.user).From("/documents/create")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", nil)).AssertRedirectContains("/documents/")
	doc := documentsOf(t, client, s.user)[0]

	if err := model.Update(client.Context(), &s.business, db.Values{"name": "Renamed Seller", "vat_registered": true}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &s.customer, db.Values{"name": "Renamed Buyer"}); err != nil {
		t.Fatal(err)
	}

	acting.Get(fmt.Sprintf("/documents/%d", doc.ID)).
		AssertOK().
		AssertInertia("Documents/Show").
		AssertProp("document.seller.name", "Seller Co.").
		AssertProp("document.buyer.name", "Buyer Ltd.").
		AssertProp("document.vat_registered", false).
		AssertProp("document.items.0.description", "Web design")
	acting.Get("/documents").
		AssertInertia("Documents/Index").
		AssertProp("documents.data.0.buyer.name", "Buyer Ltd.")

	// Editing re-takes the buyer from the chosen customer but never the seller or the VAT flags.
	acting.Put(fmt.Sprintf("/documents/%d", doc.ID), documentForm(client, s.customer.ID, "invoice", nil)).
		AssertRedirectContains("/documents/")
	fresh := reload(t, client, doc)
	if fresh.Buyer.V.Name != "Renamed Buyer" || fresh.Seller.V.Name != "Seller Co." || fresh.VATRegistered || fresh.Total.String() != "199.98" {
		t.Errorf("after edit: buyer %q, seller %q, vat %v, total %s", fresh.Buyer.V.Name, fresh.Seller.V.Name, fresh.VATRegistered, fresh.Total)
	}
}

func TestUpdatingAnOpenInvoiceReplacesItemsAndTotalsButKeepsTheNumber(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, true)
	acting := client.ActingAs(&s.user).From("/documents/create")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", nil)).AssertRedirectContains("/documents/")
	doc := documentsOf(t, client, s.user)[0]

	acting.Get(fmt.Sprintf("/documents/%d/edit", doc.ID)).
		AssertOK().
		AssertInertia("Documents/Edit").
		AssertProp("document.number", doc.Number).
		AssertProp("business.vat_registered", true)

	acting.Put(fmt.Sprintf("/documents/%d", doc.ID), documentForm(client, s.customer.ID, "receipt", map[string]string{
		"items[0][description]": "Hosting", "items[0][quantity]": "1.5", "items[0][unit_price]": "33.33",
		"items[1][description]": "Domain", "items[1][quantity]": "1", "items[1][unit_price]": "10",
		"due_date": "2099-01-01", "language": "en", "notes": "Updated",
	})).
		AssertRedirect(fmt.Sprintf("/documents/%d", doc.ID)).
		AssertSessionHas("status", "บันทึกเอกสารแล้ว")

	fresh := reload(t, client, doc)
	if fresh.Number != doc.Number || fresh.Type != models.Invoice || fresh.Language != "en" || *fresh.Notes != "Updated" || fresh.DueDate == nil {
		t.Errorf("header after update: %+v", fresh)
	}
	if fresh.Subtotal.String() != "60.00" || fresh.VATAmount.String() != "4.20" || fresh.Total.String() != "64.20" {
		t.Errorf("totals are %s / %s / %s", fresh.Subtotal, fresh.VATAmount, fresh.Total)
	}
	items := itemsOf(t, client, doc)
	if len(items) != 2 || items[0].Description != "Hosting" || items[0].Amount.String() != "50.00" || items[1].Position != 2 {
		t.Errorf("items are %+v", items)
	}
	client.AssertDatabaseCount("document_items", 2)
}

func TestDocumentsThatCannotBeEditedAreRefusedAndUnchanged(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	cases := map[string]models.Document{
		"receipt":        createDocument(client, s, withStatus(models.Receipt, models.StatusOpen)),
		"closed invoice": createDocument(client, s, withStatus(models.Invoice, models.StatusClosed)),
		"void invoice":   createDocument(client, s, withStatus(models.Invoice, models.StatusVoid)),
		"void quotation": createDocument(client, s, withStatus(models.Quotation, models.StatusVoid)),
	}
	acting := client.ActingAs(&s.user).From("/documents")

	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			acting.Put(fmt.Sprintf("/documents/%d", doc.ID), documentForm(client, s.customer.ID, "invoice", map[string]string{
				"items[0][description]": "Changed",
			})).
				AssertRedirectBack().
				AssertSessionHas("error", notEditable)
			acting.Get(fmt.Sprintf("/documents/%d/edit", doc.ID)).
				AssertRedirect(fmt.Sprintf("/documents/%d", doc.ID)).
				AssertSessionHas("error", notEditable)

			fresh := reload(t, client, doc)
			if fresh.Total.String() != "0.00" || fresh.Status != doc.Status {
				t.Errorf("document changed: %+v", fresh)
			}
			if items := itemsOf(t, client, doc); len(items) != 1 || items[0].Description == "Changed" {
				t.Errorf("items changed: %+v", items)
			}
		})
	}
}

func TestConvertingAQuotationIssuesAnInvoiceAndClosesTheQuotation(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, true)
	acting := client.ActingAs(&s.user).From("/documents/create")
	acting.Post("/documents", documentForm(client, s.customer.ID, "quotation", map[string]string{
		"notes": "Copy me", "language": "en", "items[1][description]": "Second", "items[1][quantity]": "3", "items[1][unit_price]": "1.10",
	})).AssertRedirectContains("/documents/")
	quotation := documentsOf(t, client, s.user)[0]
	path := fmt.Sprintf("/documents/%d/conversion", quotation.ID)

	acting.Post(path, url.Values{}).AssertRedirectContains("/documents/").AssertSessionHas("status", "ออกใบแจ้งหนี้แล้ว")

	docs := documentsOf(t, client, s.user)
	if len(docs) != 2 {
		t.Fatalf("got %d documents, want 2", len(docs))
	}
	invoice := docs[1]
	if reload(t, client, quotation).Status != models.StatusClosed {
		t.Error("the quotation should be closed")
	}
	if invoice.Type != models.Invoice || invoice.Status != models.StatusOpen || invoice.Number != "INV-"+period(client)+"-0001" ||
		invoice.SourceDocumentID == nil || *invoice.SourceDocumentID != quotation.ID || invoice.IssueDate != today(client) ||
		invoice.Language != "en" || invoice.Notes == nil || *invoice.Notes != "Copy me" || !invoice.VATRegistered ||
		invoice.Total.String() != quotation.Total.String() || invoice.Seller.V != quotation.Seller.V || invoice.Buyer.V != quotation.Buyer.V ||
		invoice.CustomerID != s.customer.ID {
		t.Errorf("invoice is %+v", invoice)
	}
	items := itemsOf(t, client, invoice)
	if len(items) != 2 || items[0].Description != "Web design" || items[1].Description != "Second" || items[1].Amount.String() != "3.30" {
		t.Errorf("items are %+v", items)
	}

	acting.Post(path, url.Values{}).AssertRedirectBack().AssertSessionHas("error", notConvertibl)
	client.AssertDatabaseCount("documents", 2)

	acting.Get(fmt.Sprintf("/documents/%d", invoice.ID)).
		AssertInertia("Documents/Show").
		AssertProp("source.number", quotation.Number)
	acting.Get(fmt.Sprintf("/documents/%d", quotation.ID)).
		AssertInertia("Documents/Show").
		AssertProp("issued.number", invoice.Number).
		AssertProp("issued.type", "invoice")
}

func TestANoteIsCopiedOntoTheInvoiceButNotOntoTheReceipt(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, true)
	acting := client.ActingAs(&s.user).From("/documents")
	acting.Post("/documents", documentForm(client, s.customer.ID, "quotation", map[string]string{"notes": "ราคานี้ยืนราคา 30 วัน"})).
		AssertRedirectContains("/documents/")
	quotation := documentsOf(t, client, s.user)[0]

	acting.Post(fmt.Sprintf("/documents/%d/conversion", quotation.ID), url.Values{}).AssertRedirectContains("/documents/")
	invoice := documentsOf(t, client, s.user)[1]
	if invoice.Notes == nil || *invoice.Notes != "ราคานี้ยืนราคา 30 วัน" {
		t.Fatalf("the invoice notes are %v", invoice.Notes)
	}

	acting.Post(fmt.Sprintf("/documents/%d/conversion", invoice.ID), url.Values{}).AssertRedirectContains("/documents/")
	receipt := documentsOf(t, client, s.user)[2]
	if receipt.Type != models.Receipt || receipt.Notes != nil {
		t.Errorf("the receipt is %+v", receipt)
	}

	// A receipt made directly keeps what was typed.
	acting.Post("/documents", documentForm(client, s.customer.ID, "receipt", map[string]string{"notes": "Paid in cash"})).
		AssertRedirectContains("/documents/")
	direct := documentsOf(t, client, s.user)[3]
	if direct.Notes == nil || *direct.Notes != "Paid in cash" {
		t.Errorf("the direct receipt notes are %v", direct.Notes)
	}
}

func TestAReceiptHasNoDueDate(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	acting := client.ActingAs(&s.user).From("/documents")
	due := today(client).AddDays(30).String()

	acting.Post("/documents", documentForm(client, s.customer.ID, "receipt", map[string]string{"due_date": due})).
		AssertRedirectContains("/documents/")
	acting.Post("/documents", documentForm(client, s.customer.ID, "invoice", map[string]string{"due_date": due})).
		AssertRedirectContains("/documents/")
	// The date is dropped, not validated, so one before the issue date is no error either.
	acting.Post("/documents", documentForm(client, s.customer.ID, "receipt", map[string]string{"due_date": today(client).AddDays(-1).String()})).
		AssertRedirectContains("/documents/")
	docs := documentsOf(t, client, s.user)
	receipt, invoice := docs[0], docs[1]
	if receipt.DueDate != nil || docs[2].DueDate != nil {
		t.Errorf("the receipt due date is %v", receipt.DueDate)
	}
	if invoice.DueDate == nil || invoice.DueDate.String() != due {
		t.Fatalf("the invoice due date is %v", invoice.DueDate)
	}

	acting.Post(fmt.Sprintf("/documents/%d/conversion", invoice.ID), url.Values{}).AssertRedirectContains("/documents/")
	if converted := documentsOf(t, client, s.user)[3]; converted.Type != models.Receipt || converted.DueDate != nil {
		t.Errorf("the converted receipt is %+v", converted)
	}
}

func TestAClosedDocumentLinksOnlyToALiveDocumentOfItsOwnerIssuedFromIt(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	other := newShop(client, false)
	acting := client.ActingAs(&s.user)
	quotation := createDocument(client, s, withStatus(models.Quotation, models.StatusClosed))
	issuedFrom := func(shop shop, status models.DocumentStatus) models.Document {
		return createDocument(client, shop, func(d *models.Document) {
			d.Type = models.Invoice
			d.Status = status
			d.SourceDocumentID = &quotation.ID
		})
	}
	issuedFrom(s, models.StatusVoid)
	issuedFrom(other, models.StatusOpen)

	acting.Get(fmt.Sprintf("/documents/%d", quotation.ID)).AssertInertia("Documents/Show").AssertPropMissing("issued")

	live := issuedFrom(s, models.StatusClosed)

	acting.Get(fmt.Sprintf("/documents/%d", quotation.ID)).
		AssertInertia("Documents/Show").
		AssertProp("issued.id", live.ID).
		AssertProp("issued.number", live.Number)
}

func TestConvertingAnInvoiceIssuesAReceipt(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	invoice := createDocument(client, s, withStatus(models.Invoice, models.StatusOpen))
	acting := client.ActingAs(&s.user).From("/documents")

	acting.Post(fmt.Sprintf("/documents/%d/conversion", invoice.ID), url.Values{}).
		AssertRedirectContains("/documents/").
		AssertSessionHas("status", "ออกใบเสร็จแล้ว")

	receipt := documentsOf(t, client, s.user)[1]
	if receipt.Type != models.Receipt || receipt.Number != "RE-"+period(client)+"-0001" || *receipt.SourceDocumentID != invoice.ID {
		t.Errorf("receipt is %+v", receipt)
	}
	if reload(t, client, invoice).Status != models.StatusClosed {
		t.Error("the invoice should be closed")
	}
}

func TestDocumentsThatCannotBeConvertedAreRefused(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	cases := map[string]models.Document{
		"receipt":        createDocument(client, s, withStatus(models.Receipt, models.StatusOpen)),
		"closed invoice": createDocument(client, s, withStatus(models.Invoice, models.StatusClosed)),
		"void quotation": createDocument(client, s, withStatus(models.Quotation, models.StatusVoid)),
	}
	acting := client.ActingAs(&s.user).From("/documents")

	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			acting.Post(fmt.Sprintf("/documents/%d/conversion", doc.ID), url.Values{}).
				AssertRedirectBack().
				AssertSessionHas("error", notConvertibl)

			if reload(t, client, doc).Status != doc.Status {
				t.Error("the status changed")
			}
		})
	}
	client.AssertDatabaseCount("documents", 3)
	client.AssertDatabaseEmpty("document_sequences")
}

func TestVoidingAnOpenInvoice(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	invoice := createDocument(client, s, withStatus(models.Invoice, models.StatusOpen))

	client.ActingAs(&s.user).From("/documents/1").
		Post(fmt.Sprintf("/documents/%d/void", invoice.ID), url.Values{}).
		AssertRedirectBack().
		AssertSessionHas("status", "ยกเลิกเอกสารแล้ว")

	if reload(t, client, invoice).Status != models.StatusVoid {
		t.Error("the invoice should be void")
	}
}

func TestAClosedInvoiceCannotBeVoided(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	invoice := createDocument(client, s, withStatus(models.Invoice, models.StatusClosed))
	voided := createDocument(client, s, withStatus(models.Invoice, models.StatusVoid))
	acting := client.ActingAs(&s.user).From("/documents/1")

	acting.Post(fmt.Sprintf("/documents/%d/void", invoice.ID), url.Values{}).
		AssertRedirectBack().
		AssertSessionHas("error", notVoidable)
	acting.Post(fmt.Sprintf("/documents/%d/void", voided.ID), url.Values{}).
		AssertRedirectBack().
		AssertSessionHas("error", notVoidable)

	if reload(t, client, invoice).Status != models.StatusClosed || reload(t, client, voided).Status != models.StatusVoid {
		t.Error("a status changed")
	}
}

func TestVoidingAReceiptReopensItsInvoice(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	invoice := createDocument(client, s, withStatus(models.Invoice, models.StatusOpen))
	acting := client.ActingAs(&s.user).From("/documents")
	acting.Post(fmt.Sprintf("/documents/%d/conversion", invoice.ID), url.Values{}).AssertRedirectContains("/documents/")
	receipt := documentsOf(t, client, s.user)[1]
	if reload(t, client, invoice).Status != models.StatusClosed {
		t.Fatal("the invoice should be closed after conversion")
	}

	// The invoice is closed, so it cannot be voided until the receipt is.
	acting.Post(fmt.Sprintf("/documents/%d/void", invoice.ID), url.Values{}).
		AssertRedirectBack().
		AssertSessionHas("error", notVoidable)

	acting.Post(fmt.Sprintf("/documents/%d/void", receipt.ID), url.Values{}).
		AssertRedirectBack().
		AssertSessionHas("status", "ยกเลิกเอกสารแล้ว")

	if reload(t, client, receipt).Status != models.StatusVoid || reload(t, client, invoice).Status != models.StatusOpen {
		t.Errorf("receipt %s, invoice %s", reload(t, client, receipt).Status, reload(t, client, invoice).Status)
	}

	// The reopened invoice can be converted again, and gets the next receipt number.
	acting.Post(fmt.Sprintf("/documents/%d/conversion", invoice.ID), url.Values{}).AssertRedirectContains("/documents/")
	client.AssertDatabaseHas("documents", db.Values{"user_id": s.user.ID, "number": "RE-" + period(client) + "-0002"})
}

func TestVoidingAnInvoiceReopensItsQuotation(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	acting := client.ActingAs(&s.user).From("/documents")
	acting.Post("/documents", documentForm(client, s.customer.ID, "quotation", nil)).AssertRedirectContains("/documents/")
	quotation := documentsOf(t, client, s.user)[0]
	acting.Post(fmt.Sprintf("/documents/%d/conversion", quotation.ID), url.Values{}).AssertRedirectContains("/documents/")
	invoice := documentsOf(t, client, s.user)[1]
	if reload(t, client, quotation).Status != models.StatusClosed {
		t.Fatal("the quotation should be closed after conversion")
	}

	acting.Post(fmt.Sprintf("/documents/%d/void", invoice.ID), url.Values{}).
		AssertRedirectBack().
		AssertSessionHas("status", "ยกเลิกเอกสารแล้ว")

	if reload(t, client, invoice).Status != models.StatusVoid || reload(t, client, quotation).Status != models.StatusOpen {
		t.Fatalf("invoice %s, quotation %s", reload(t, client, invoice).Status, reload(t, client, quotation).Status)
	}
	acting.Get(fmt.Sprintf("/documents/%d", quotation.ID)).AssertInertia("Documents/Show").AssertPropMissing("issued")

	// The reopened quotation can be edited.
	acting.Put(fmt.Sprintf("/documents/%d", quotation.ID), documentForm(client, s.customer.ID, "quotation", map[string]string{"notes": "Edited"})).
		AssertRedirectContains("/documents/")
	if notes := reload(t, client, quotation).Notes; notes == nil || *notes != "Edited" {
		t.Errorf("notes are %v", notes)
	}

	// Converting again issues the next invoice number, and the voided number is never reused.
	acting.Post(fmt.Sprintf("/documents/%d/conversion", quotation.ID), url.Values{}).AssertRedirectContains("/documents/")
	docs := documentsOf(t, client, s.user)
	again := docs[2]
	if again.Number != "INV-"+period(client)+"-0002" || again.SourceDocumentID == nil || *again.SourceDocumentID != quotation.ID {
		t.Errorf("the second invoice is %+v", again)
	}
	voided := reload(t, client, invoice)
	if voided.Status != models.StatusVoid || voided.Number != "INV-"+period(client)+"-0001" {
		t.Errorf("the voided invoice is %+v", voided)
	}
	acting.Get(fmt.Sprintf("/documents/%d", quotation.ID)).AssertInertia("Documents/Show").AssertProp("issued.number", again.Number)
}

func TestAnotherUsersDocumentIsNotFoundAndUnchanged(t *testing.T) {
	client := tests.New(t)
	owner := newShop(client, false)
	intruder := newShop(client, false)
	doc := createDocument(client, owner, withStatus(models.Invoice, models.StatusOpen))
	path := fmt.Sprintf("/documents/%d", doc.ID)
	acting := client.ActingAs(&intruder.user).From("/documents")

	acting.Get(path).AssertNotFound()
	acting.Get(path + "/edit").AssertNotFound()
	acting.Put(path, documentForm(client, intruder.customer.ID, "invoice", nil)).AssertNotFound()
	acting.Put(path, documentForm(client, intruder.customer.ID, "invoice", map[string]string{"items[0][quantity]": "0"})).AssertNotFound()
	acting.Post(path+"/conversion", url.Values{}).AssertNotFound()
	acting.Post(path+"/void", url.Values{}).AssertNotFound()

	client.AssertDatabaseCount("documents", 1)
	client.AssertDatabaseHas("documents", db.Values{"id": doc.ID, "user_id": owner.user.ID, "status": "open", "total": "0.00"})
	client.AssertDatabaseEmpty("document_sequences")
}

func TestTheIndexListsOnlyOwnDocumentsAndFiltersByTypeAndStatus(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	other := newShop(client, false)
	createDocument(client, s, withStatus(models.Quotation, models.StatusOpen))
	createDocument(client, s, withStatus(models.Invoice, models.StatusOpen))
	createDocument(client, s, withStatus(models.Invoice, models.StatusVoid))
	createDocument(client, other, withStatus(models.Invoice, models.StatusOpen))
	acting := client.ActingAs(&s.user)

	acting.Get("/documents").AssertInertia("Documents/Index").AssertProp("documents.total", 3)
	acting.Get("/documents?type=invoice").AssertProp("documents.total", 2).AssertProp("filters.type", "invoice")
	acting.Get("/documents?type=invoice&status=open").AssertProp("documents.total", 1)
	acting.Get("/documents?type=bogus&status=bogus").AssertProp("documents.total", 3)
}

func TestTheDashboardCountsOpenQuotationsAndInvoices(t *testing.T) {
	client := tests.New(t)
	s := newShop(client, false)
	other := newShop(client, false)
	money := func(total string) func(*models.Document) {
		return func(d *models.Document) {
			d.Type = models.Invoice
			d.Total = mustDecimal(total)
		}
	}
	createDocument(client, s, withStatus(models.Quotation, models.StatusOpen))
	createDocument(client, s, withStatus(models.Quotation, models.StatusClosed))
	createDocument(client, s, money("100.50"))
	createDocument(client, s, money("20.25"))
	createDocument(client, s, func(d *models.Document) { money("999")(d); d.Status = models.StatusVoid })
	createDocument(client, other, money("5000"))

	client.ActingAs(&s.user).Get("/dashboard").
		AssertInertia("Dashboard").
		AssertProp("open_quotations", 1).
		AssertProp("open_invoices", 2).
		AssertProp("open_invoice_total", "120.75")
}
