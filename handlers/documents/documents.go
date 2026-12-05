package documents

import (
	"errors"
	"fmt"
	"net/url"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const (
	noBusinessError  = "กรอกข้อมูลกิจการก่อนสร้างเอกสาร"
	notEditableError = "แก้ไขไม่ได้ เอกสารนี้ปิดหรือยกเลิกแล้ว"
)

type Filters struct {
	Type   string `json:"type"`
	Status string `json:"status"`
}

type CreateFilters struct {
	Type string `json:"type"`
}

type ItemForm struct {
	Description string          `json:"description"`
	Quantity    numeric.Decimal `json:"quantity"`
	Unit        *string         `json:"unit"`
	UnitPrice   numeric.Decimal `json:"unit_price"`
}

func (f *ItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Description, rule.Required, rule.Max(500)),
		rule.Field(&f.Quantity, rule.Required, rule.DecimalBetween(0, 2), rule.Min(0.01), rule.Max(9999999)),
		rule.Field(&f.Unit, rule.Max(32)),
		rule.Field(&f.UnitPrice, rule.Required, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(999999999)),
	)
}

// DocumentForm is the body of both Store and Update. Only Store reads Type.
type DocumentForm struct {
	Type       string     `json:"type"`
	CustomerID int64      `json:"customer_id"`
	IssueDate  date.Date  `json:"issue_date"`
	DueDate    *date.Date `json:"due_date"`
	Language   string     `json:"language"`
	Notes      *string    `json:"notes"`
	Items      []ItemForm `json:"items"`
}

func (f *DocumentForm) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)

	return validation.For(f,
		rule.Field(&f.Type, rule.When(r.Method == "POST", rule.Required, rule.In("quotation", "invoice", "receipt"))),
		rule.Field(&f.CustomerID, rule.Required, model.Exists[models.Customer]().Where("user_id", user.ID)),
		rule.Field(&f.IssueDate, rule.Required),
		rule.Field(&f.Language, rule.Required, rule.In("th", "en")),
		rule.Field(&f.Notes, rule.Max(2000)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)),
	), nil
}

func (f *DocumentForm) input() actions.DocumentInput {
	items := make([]actions.ItemInput, len(f.Items))
	for i, item := range f.Items {
		items[i] = actions.ItemInput{
			Description: item.Description,
			Quantity:    item.Quantity,
			Unit:        item.Unit,
			UnitPrice:   item.UnitPrice,
		}
	}

	return actions.DocumentInput{
		Type:       models.DocumentType(f.Type),
		CustomerID: f.CustomerID,
		IssueDate:  f.IssueDate,
		DueDate:    f.DueDate,
		Language:   f.Language,
		Notes:      f.Notes,
		Items:      items,
	}
}

// problem returns a validation response for what the form's rules can't see, or nil.
func (f *DocumentForm) problem() *web.Response {
	// A receipt has no due date; the action drops whatever was sent.
	if f.DueDate != nil && f.Type != string(models.Receipt) && f.DueDate.Before(f.IssueDate) {
		return web.Invalid("due_date", "ครบกำหนดต้องไม่ก่อนวันที่ออกเอกสาร")
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	documents, err := model.Related[models.Document](models.CurrentUser(r), "documents").
		When(isType(filters.Type), func(q *model.Builder[models.Document]) *model.Builder[models.Document] {
			return q.WhereEq("type", filters.Type)
		}).
		When(isStatus(filters.Status), func(q *model.Builder[models.Document]) *model.Builder[models.Document] {
			return q.WhereEq("status", filters.Status)
		}).
		OrderByDesc("issue_date").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/Index", inertia.Props{
		"documents": documents.Appends(url.Values{"type": {filters.Type}, "status": {filters.Status}}),
		"filters":   filters,
	})
}

func Create(r *web.Request) *web.Response {
	filters, err := r.Query[CreateFilters]()
	if err != nil {
		return web.Fail(err)
	}
	if !isType(filters.Type) {
		filters.Type = string(models.Quotation)
	}

	user := models.CurrentUser(r)
	business, err := model.Related[models.Business](user, "business").First(r)
	if db.IsNotFound(err) {
		return web.Redirect("/business/edit").With("error", noBusinessError)
	}
	if err != nil {
		return web.Fail(err)
	}

	customers, err := customerOptions(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/Create", inertia.Props{
		"type":      filters.Type,
		"customers": customers,
		"business":  inertia.Props{"vat_registered": business.VATRegistered, "vat_rate": business.VATRate},
		"today":     actions.Today(r),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[DocumentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if problem := form.problem(); problem != nil {
		return problem
	}

	doc, err := actions.CreateDocument(r, models.CurrentUser(r), form.input())
	if errors.Is(err, actions.ErrNoBusiness) {
		return web.Redirect("/business/edit").With("error", noBusinessError)
	}
	if errors.Is(err, actions.ErrAmountTooLarge) {
		return amountTooLarge()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/documents/%d", doc.ID)).With("status", "สร้างเอกสารแล้ว")
}

func Show(r *web.Request) *web.Response {
	doc, err := model.Related[models.Document](models.CurrentUser(r), "documents").FromRoute(r, "document")
	if err != nil {
		return web.Fail(err)
	}

	if err := loadItems(r, &doc); err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"document": doc}
	if doc.SourceDocumentID != nil {
		source, err := model.Related[models.Document](models.CurrentUser(r), "documents").WhereEq("id", *doc.SourceDocumentID).First(r)
		if err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
		if err == nil {
			props["source"] = link(source)
		}
	}
	if doc.Status == models.StatusClosed {
		issued, err := model.Related[models.Document](models.CurrentUser(r), "documents").
			WhereEq("source_document_id", doc.ID).
			Where("status", "<>", string(models.StatusVoid)).
			OrderBy("id").
			First(r)
		if err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
		if err == nil {
			props["issued"] = link(issued)
		}
	}

	return inertia.Render("Documents/Show", props)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	doc, err := model.Related[models.Document](user, "documents").FromRoute(r, "document")
	if err != nil {
		return web.Fail(err)
	}
	if !editable(doc) {
		return web.Redirect(fmt.Sprintf("/documents/%d", doc.ID)).With("error", notEditableError)
	}

	if err := loadItems(r, &doc); err != nil {
		return web.Fail(err)
	}
	customers, err := customerOptions(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/Edit", inertia.Props{
		"document":  doc,
		"customers": customers,
		"business":  inertia.Props{"vat_registered": doc.VATRegistered, "vat_rate": doc.VATRate},
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	doc, err := model.Related[models.Document](user, "documents").FromRoute(r, "document")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DocumentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if problem := form.problem(); problem != nil {
		return problem
	}

	err = actions.UpdateDocument(r, user, doc.ID, form.input())
	if errors.Is(err, actions.ErrNotEditable) {
		return web.Back().With("error", notEditableError)
	}
	if errors.Is(err, actions.ErrAmountTooLarge) {
		return amountTooLarge()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/documents/%d", doc.ID)).With("status", "บันทึกเอกสารแล้ว")
}

// link is what a page needs to point at another document.
func link(doc models.Document) inertia.Props {
	return inertia.Props{"id": doc.ID, "number": doc.Number, "type": doc.Type}
}

func amountTooLarge() *web.Response {
	return web.Invalid("items", "ยอดรวมสูงเกินกว่าที่ระบบรองรับ")
}

func editable(doc models.Document) bool {
	return doc.Status == models.StatusOpen && doc.Type != models.Receipt
}

func loadItems(r *web.Request, doc *models.Document) error {
	items, err := model.Query[models.DocumentItem]().WhereEq("document_id", doc.ID).OrderBy("position").Get(r)
	doc.Items = items

	return err
}

func customerOptions(r *web.Request, user *models.User) ([]inertia.Props, error) {
	customers, err := model.Related[models.Customer](user, "customers").OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}

	options := make([]inertia.Props, len(customers))
	for i, customer := range customers {
		options[i] = inertia.Props{"id": customer.ID, "name": customer.Name}
	}

	return options, nil
}

func isType(value string) bool {
	switch models.DocumentType(value) {
	case models.Quotation, models.Invoice, models.Receipt:
		return true
	}

	return false
}

func isStatus(value string) bool {
	switch models.DocumentStatus(value) {
	case models.StatusOpen, models.StatusClosed, models.StatusVoid:
		return true
	}

	return false
}
