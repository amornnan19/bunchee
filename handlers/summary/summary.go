package summary

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Year int `json:"year"`
}

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	current := actions.Today(r).Year
	year := filters.Year
	if year < 2000 || year > current {
		year = current
	}

	months, err := actions.MonthlySummary(r, models.CurrentUser(r).ID, year)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Summary", inertia.Props{
		"year":   year,
		"months": months,
		"totals": actions.SummaryTotals(months),
		"years":  []int{current, current - 1, current - 2},
	})
}
