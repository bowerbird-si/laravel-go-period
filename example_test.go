package period_test

import (
	"fmt"
	"time"

	"github.com/bowerbird-si/laravel-go-period"
)

func Example() {
	first, err := period.FromDay(2024, 2, 29, time.UTC, period.IncludeStartExcludeEnd)
	if err != nil {
		return
	}
	next, err := period.FromDay(2024, 3, 1, time.UTC, period.IncludeStartExcludeEnd)
	if err != nil {
		return
	}
	fmt.Println(first.Abuts(next), first.Overlaps(next))
	// Output: true false
}
