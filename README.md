# laravel-go-period

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-period/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-period/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-period) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-period/) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%2064%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`league/period`](https://github.com/thephpleague/period): calendar intervals, booking conflicts and text timelines for Laravel.

Check for overlapping bookings, find gaps and split a calendar window into smaller periods.
The default interval includes the start and excludes the end, so a booking can start exactly
when the previous one finishes.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-period@v0.1.0
```

```go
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
```

## PHP parity

<!-- kit:parity -->
Follows [league/period](https://github.com/thephpleague/period) 5.4.0 (commit `19604a9d3d31`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| core | 236 | 140 | 96 | 0 | 64 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-period/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Use native date layouts and explicit time zones. The date parser accepts dates and timestamps.
Relative durations accept signed numeric units, such as `1 month -2 days`. PHP’s free-form
date expressions and recurrence-only DatePeriod inputs are outside this API. Both endpoints
must fit UTC years 1 through 9999. Calendar operations use the installed time zone rules.
Historical results can vary between time zone database releases.

Ranges stop with an error on a step that fails to advance. Sequence operations use native
collection conventions. Charts write plain text without terminal colour codes. Chart width,
padding and label size are bounded. Native constructors and typed errors replace PHP state restoration and exception factories.
Clock durations use checked integer arithmetic. See the [migration guide](https://github.com/bowerbird-si/laravel-go-period/blob/main/docs/migrating-from-php.md).

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-period/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-period` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
11 tests · 64 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-period`](https://github.com/bowerbird-si/laravel-rust-period): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [league/period](https://github.com/thephpleague/period). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
