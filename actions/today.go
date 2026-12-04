package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
)

// A fixed offset rather than a named zone: Thailand has no daylight saving, and this needs no tzdata in the image.
var bangkok = time.FixedZone("Asia/Bangkok", 7*60*60)

// Today is the calendar date in Thailand. Document dates and number periods use it, so a server running in UTC
// does not date a document issued after midnight Bangkok time to the previous day or month.
func Today(ctx context.Context) date.Date {
	return date.TodayIn(ctx, bangkok)
}
