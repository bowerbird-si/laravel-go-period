package laravelperiod

import (
	"github.com/bowerbird-si/laravel-go-period"
	"go.laravel.com/validation"
	"testing"
	"time"
)

func TestAvailable(t *testing.T) {
	p, err := period.FromDay(2024, 2, 29, time.UTC, 0)
	if err != nil {
		t.Fatal(err)
	}
	r := Available{Bookings: period.Sequence{p}}
	for text, ok := range map[string]bool{"2024-03-01T00:00:00Z/PT1H": true, "2024-02-29T23:59:59Z/PT1H": false, "invalid": false, "2024-03-01T00:00:00Z/PT0S": false} {
		err := r.Validate(t.Context(), validation.Field{Value: text})
		if (err == nil) != ok {
			t.Fatal(text, err)
		}
	}
}
