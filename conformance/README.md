# Conformance

The [Rust twin](https://github.com/bowerbird-si/laravel-rust-period/tree/main/conformance)
owns the PHP oracle. Each entry in the calendar fixture’s cases array counts once.
Run `scripts/kit parity sync` to copy the fixtures at the commit in `parity.toml`.
Run `go test . -run TestCalendar` to compare them.

Set `PERIOD_CORPUS` to the absolute path of the JSON Lines file produced by the
owner’s comparison generator to repeat the larger differential run.
