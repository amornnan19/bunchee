package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	ErrNotEditable    = errors.New("documents: the document can no longer be edited")
	ErrNotConvertible = errors.New("documents: the document can't be converted")
	ErrNotVoidable    = errors.New("documents: the document can't be voided")
	ErrNoBusiness     = errors.New("documents: the user has no business profile")
	ErrAmountTooLarge = errors.New("documents: the total doesn't fit a document")
)

// maxTotal is the exclusive bound of the decimal(14,2) money columns.
var maxTotal = numeric.MustParse("1000000000000")

var numberPrefixes = map[models.DocumentType]string{
	models.Quotation: "QT",
	models.Invoice:   "INV",
	models.Receipt:   "RE",
}

type ItemInput struct {
	Description string
	Quantity    numeric.Decimal
	Unit        *string
	UnitPrice   numeric.Decimal
}

type DocumentInput struct {
	Type       models.DocumentType
	CustomerID int64
	IssueDate  date.Date
	DueDate    *date.Date
	Language   string
	Notes      *string
	Items      []ItemInput
}

// DocumentTotals computes every money figure of a document from validated input. Nothing a client sends for an
// amount or a total is read; the page's preview is only a preview.
func DocumentTotals(items []ItemInput, vatRegistered bool, vatRate numeric.Decimal) (subtotal, vat, total numeric.Decimal, amounts []numeric.Decimal) {
	subtotal = numeric.New(0, 2)
	amounts = make([]numeric.Decimal, len(items))
	for i, item := range items {
		amounts[i] = item.Quantity.Mul(item.UnitPrice).Round(2)
		subtotal = subtotal.Add(amounts[i])
	}

	vat = numeric.New(0, 2)
	if vatRegistered {
		vat = subtotal.Mul(vatRate).Div(numeric.FromInt(100), 2)
	}

	return subtotal, vat, subtotal.Add(vat), amounts
}

// NextDocumentNumber takes the next number of the user's sequence for the type and the issue date's month. It
// must run inside a transaction: the sequence row stays locked until the document that uses the number commits.
func NextDocumentNumber(ctx context.Context, userID int64, typ models.DocumentType, issue date.Date) (string, error) {
	if !db.InTransaction(ctx) {
		return "", errors.New("documents: NextDocumentNumber must run inside a transaction")
	}

	period := issue.Format("200601")
	last, err := db.SelectOne[int64](ctx,
		`insert into document_sequences (user_id, type, period, last_number, created_at, updated_at)
		values (?, ?, ?, 1, now(), now())
		on conflict (user_id, type, period) do update
		set last_number = document_sequences.last_number + 1, updated_at = now()
		returning last_number`,
		userID, string(typ), period)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s-%s-%04d", numberPrefixes[typ], period, last), nil
}

// CreateDocument stores a new document of in.Type for the user, taking its number and snapshotting the seller
// and buyer.
func CreateDocument(ctx context.Context, user *models.User, in DocumentInput) (*models.Document, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Document, error) {
		business, err := model.Related[models.Business](user, "business").First(ctx)
		if db.IsNotFound(err) {
			return nil, ErrNoBusiness
		}
		if err != nil {
			return nil, err
		}

		customer, err := customerOf(ctx, user, in.CustomerID)
		if err != nil {
			return nil, err
		}

		items := toItems(in.Items)
		subtotal, vat, total, amounts := DocumentTotals(in.Items, business.VATRegistered, business.VATRate)
		if total.Cmp(maxTotal) >= 0 {
			return nil, ErrAmountTooLarge
		}

		number, err := NextDocumentNumber(ctx, user.ID, in.Type, in.IssueDate)
		if err != nil {
			return nil, err
		}

		// A receipt is proof of payment, so it has nothing to be due.
		dueDate := in.DueDate
		if in.Type == models.Receipt {
			dueDate = nil
		}

		doc := models.Document{
			UserID:        user.ID,
			CustomerID:    customer.ID,
			Type:          in.Type,
			Status:        models.StatusOpen,
			Number:        number,
			IssueDate:     in.IssueDate,
			DueDate:       dueDate,
			Language:      in.Language,
			VATRegistered: business.VATRegistered,
			VATRate:       business.VATRate,
			Subtotal:      subtotal,
			VATAmount:     vat,
			Total:         total,
			Seller:        db.NewJSON(sellerOf(business)),
			Buyer:         db.NewJSON(buyerOf(customer)),
			Notes:         in.Notes,
		}
		if err := model.Create(ctx, &doc); err != nil {
			return nil, err
		}

		if err := insertItems(ctx, doc.ID, items, amounts); err != nil {
			return nil, err
		}
		doc.Items = items

		return &doc, nil
	})
}

// UpdateDocument replaces the items and the editable fields of an open quotation or invoice. The type, number
// and VAT flags stay as they were, and the buyer snapshot is re-taken from the chosen customer.
func UpdateDocument(ctx context.Context, user *models.User, docID int64, in DocumentInput) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		doc, err := lockDocument(ctx, user, docID)
		if err != nil {
			return err
		}
		if doc.Status != models.StatusOpen || doc.Type == models.Receipt {
			return ErrNotEditable
		}

		customer, err := customerOf(ctx, user, in.CustomerID)
		if err != nil {
			return err
		}

		items := toItems(in.Items)
		subtotal, vat, total, amounts := DocumentTotals(in.Items, doc.VATRegistered, doc.VATRate)
		if total.Cmp(maxTotal) >= 0 {
			return ErrAmountTooLarge
		}

		if _, err := model.Query[models.DocumentItem]().WhereEq("document_id", doc.ID).Delete(ctx); err != nil {
			return err
		}
		if err := insertItems(ctx, doc.ID, items, amounts); err != nil {
			return err
		}

		return model.Update(ctx, &doc, db.Values{
			"customer_id": customer.ID,
			"issue_date":  in.IssueDate,
			"due_date":    in.DueDate,
			"language":    in.Language,
			"notes":       in.Notes,
			"subtotal":    subtotal,
			"vat_amount":  vat,
			"total":       total,
			"buyer":       db.NewJSON(buyerOf(customer)),
		})
	})
}

// ConvertDocument issues an invoice from an open quotation, or a receipt from an open invoice, and closes the
// source.
func ConvertDocument(ctx context.Context, user *models.User, sourceID int64) (*models.Document, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Document, error) {
		source, err := lockDocument(ctx, user, sourceID)
		if err != nil {
			return nil, err
		}
		if source.Status != models.StatusOpen || source.Type == models.Receipt {
			return nil, ErrNotConvertible
		}

		items, err := model.Query[models.DocumentItem]().WhereEq("document_id", source.ID).OrderBy("position").Get(ctx)
		if err != nil {
			return nil, err
		}

		child := models.Invoice
		if source.Type == models.Invoice {
			child = models.Receipt
		}
		today := Today(ctx)

		number, err := NextDocumentNumber(ctx, user.ID, child, today)
		if err != nil {
			return nil, err
		}

		doc := models.Document{
			UserID:           user.ID,
			CustomerID:       source.CustomerID,
			SourceDocumentID: &source.ID,
			Type:             child,
			Status:           models.StatusOpen,
			Number:           number,
			IssueDate:        today,
			Language:         source.Language,
			VATRegistered:    source.VATRegistered,
			VATRate:          source.VATRate,
			Subtotal:         source.Subtotal,
			VATAmount:        source.VATAmount,
			Total:            source.Total,
			Seller:           source.Seller,
			Buyer:            source.Buyer,
		}
		// A quotation's note (a price validity, say) must not be printed on the tax invoice's receipt.
		if child != models.Receipt {
			doc.Notes = source.Notes
		}
		if err := model.Create(ctx, &doc); err != nil {
			return nil, err
		}

		copies := make([]models.DocumentItem, len(items))
		for i, item := range items {
			item.ID, item.DocumentID = 0, doc.ID
			copies[i] = item
		}
		if err := model.InsertMany(ctx, copies); err != nil {
			return nil, err
		}
		doc.Items = copies

		if err := model.Update(ctx, &source, db.Values{"status": models.StatusClosed}); err != nil {
			return nil, err
		}

		return &doc, nil
	})
}

// VoidDocument voids an open document. Voiding a document issued from another reopens its source.
func VoidDocument(ctx context.Context, user *models.User, docID int64) error {
	// The source id never changes, so reading it before the transaction only decides which rows to lock.
	peek, err := model.Related[models.Document](user, "documents").WhereEq("id", docID).First(ctx)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		// A source always has a lower id than the document issued from it, so this is ascending id order.
		var source *models.Document
		if peek.SourceDocumentID != nil {
			locked, err := lockDocument(ctx, user, *peek.SourceDocumentID)
			if err != nil && !db.IsNotFound(err) {
				return err
			}
			if err == nil {
				source = &locked
			}
		}

		doc, err := lockDocument(ctx, user, docID)
		if err != nil {
			return err
		}
		if doc.Status != models.StatusOpen {
			return ErrNotVoidable
		}

		if err := model.Update(ctx, &doc, db.Values{"status": models.StatusVoid}); err != nil {
			return err
		}

		if source != nil && source.Status == models.StatusClosed {
			return model.Update(ctx, source, db.Values{"status": models.StatusOpen})
		}

		return nil
	})
}

// lockDocument re-reads the user's document under a row lock. Callers check the status on the returned row.
func lockDocument(ctx context.Context, user *models.User, id int64) (models.Document, error) {
	return model.Related[models.Document](user, "documents").WhereEq("id", id).LockForUpdate().First(ctx)
}

func customerOf(ctx context.Context, user *models.User, id int64) (models.Customer, error) {
	return model.Related[models.Customer](user, "customers").WhereEq("id", id).First(ctx)
}

func toItems(in []ItemInput) []models.DocumentItem {
	items := make([]models.DocumentItem, len(in))
	for i, item := range in {
		items[i] = models.DocumentItem{
			Position:    i + 1,
			Description: item.Description,
			Quantity:    item.Quantity,
			Unit:        item.Unit,
			UnitPrice:   item.UnitPrice,
		}
	}

	return items
}

func insertItems(ctx context.Context, docID int64, items []models.DocumentItem, amounts []numeric.Decimal) error {
	for i := range items {
		items[i].DocumentID = docID
		items[i].Amount = amounts[i]
	}

	return model.InsertMany(ctx, items)
}

func sellerOf(b models.Business) models.Party {
	return models.Party{
		Name:       b.Name,
		Address:    b.Address,
		TaxID:      deref(b.TaxID),
		BranchCode: b.BranchCode,
		Phone:      deref(b.Phone),
		Email:      deref(b.Email),
	}
}

func buyerOf(c models.Customer) models.Party {
	return models.Party{
		Name:       c.Name,
		Address:    deref(c.Address),
		TaxID:      deref(c.TaxID),
		BranchCode: deref(c.BranchCode),
		Phone:      deref(c.Phone),
		Email:      deref(c.Email),
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
