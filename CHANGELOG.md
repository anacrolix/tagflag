# Changelog

All notable changes to [anacrolix/tagflag](https://github.com/anacrolix/tagflag) are documented in this file.

## [v1.4.1] - 2026-12-10

Usage output now shows defaults for options whose zero value means something, and the module
requires Go 1.21. No API changes.

**Behaviour changes:**

- Usage shows the default of bool and numeric options (including `time.Duration` and `Bytes`)
  even when it is the zero value, so a bool flag prints `(Default: false)` like one defaulting to
  true prints `(Default: true)`. Empty strings, slices and nil pointers still show no default.
  Fixes [anacrolix/confluence#39](https://github.com/anacrolix/confluence/issues/39) (#6, `76d64dd`)
- The `go` directive is now `go 1.21` (was `go 1.12`), and the module no longer depends on
  `stretchr/testify` or `missinggo` v1 (#4, `66e2eff`)

Changes:

- Tests use go-quicktest/qt instead of testify, and CI now builds and tests every push and pull
  request (#4, #5)
