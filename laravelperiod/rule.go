// Package laravelperiod checks booking windows in Laravel form validation.
package laravelperiod

import (
	"context"
	"github.com/bowerbird-si/laravel-go-period"
	"go.laravel.com/validation"
	"time"
)

// Available checks an RFC 3339 start/end field against existing bookings.
type Available struct{ Bookings period.Sequence }

// Validate allows back-to-back bookings with the default half-open bounds.
func (a Available) Validate(_ context.Context, field validation.Field) error {
	s, ok := field.Value.(string)
	candidate, err := period.FromISO8601(time.RFC3339, s, time.UTC, period.IncludeStartExcludeEnd)
	if !ok || err != nil || !candidate.StartDate().Before(candidate.EndDate()) {
		return field.Fail("Enter a non-empty booking interval.")
	}
	for _, p := range a.Bookings {
		if candidate.Overlaps(p) {
			return field.Fail("This time is already booked.")
		}
	}
	return nil
}
