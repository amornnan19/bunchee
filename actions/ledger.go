package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// MonthSummary is one month of the summary. Every figure is before VAT.
type MonthSummary struct {
	Month       date.Date       `json:"month" db:"month"`
	Receipts    numeric.Decimal `json:"receipts" db:"receipts"`
	OtherIncome numeric.Decimal `json:"other_income" db:"other_income"`
	Expenses    numeric.Decimal `json:"expenses" db:"expenses"`
	Net         numeric.Decimal `json:"net" db:"-"`
}

// MonthlySummary returns exactly 12 months of the year, months without data as zeros. Receipts come from the
// subtotal of live receipts, never from ledger entries; a void receipt counts nothing.
func MonthlySummary(ctx context.Context, userID int64, year int) ([]MonthSummary, error) {
	first := date.Date{Year: year, Month: time.January, Day: 1}
	next := first.AddYears(1)

	rows, err := db.Select[MonthSummary](ctx, `
		select month, sum(receipts) as receipts, sum(other_income) as other_income, sum(expenses) as expenses
		from (
			select date_trunc('month', issue_date)::date as month,
				subtotal as receipts, 0::numeric(14,2) as other_income, 0::numeric(14,2) as expenses
			from documents
			where user_id = ? and type = 'receipt' and status <> 'void' and issue_date >= ? and issue_date < ?
			union all
			select date_trunc('month', entry_date)::date,
				0::numeric(14,2),
				case when kind = 'income' then amount else 0::numeric(14,2) end,
				case when kind = 'expense' then amount else 0::numeric(14,2) end
			from ledger_entries
			where user_id = ? and entry_date >= ? and entry_date < ?
		) as figures
		group by month`,
		userID, first, next, userID, first, next)
	if err != nil {
		return nil, err
	}

	byMonth := make(map[time.Month]MonthSummary, len(rows))
	for _, row := range rows {
		byMonth[row.Month.Month] = row
	}

	zero := numeric.MustParse("0.00")
	months := make([]MonthSummary, 12)
	for i := range months {
		month := time.Month(i + 1)
		row, ok := byMonth[month]
		if !ok {
			row = MonthSummary{Receipts: zero, OtherIncome: zero, Expenses: zero}
		}
		row.Month = date.Date{Year: year, Month: month, Day: 1}
		row.Net = row.Receipts.Add(row.OtherIncome).Sub(row.Expenses)
		months[i] = row
	}

	return months, nil
}

// SummaryTotals sums the columns of the months.
func SummaryTotals(months []MonthSummary) MonthSummary {
	zero := numeric.MustParse("0.00")
	totals := MonthSummary{Receipts: zero, OtherIncome: zero, Expenses: zero}
	for _, month := range months {
		totals.Receipts = totals.Receipts.Add(month.Receipts)
		totals.OtherIncome = totals.OtherIncome.Add(month.OtherIncome)
		totals.Expenses = totals.Expenses.Add(month.Expenses)
	}
	totals.Net = totals.Receipts.Add(totals.OtherIncome).Sub(totals.Expenses)

	return totals
}
