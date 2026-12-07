package main

import _ "embed"

// fileConfig holds the check's top-level keys in .fitnessrc.json, which
// --describe lists.
type fileConfig struct {
	// PerfMarginPct is how many percent of main's median CPU time a check
	// may grow by on a pull request. A missing, zero or negative value takes the
	// default.
	PerfMarginPct int `json:"perfMarginPct"`
	// PerfMarginMs is how many milliseconds a check may grow by when that
	// is more than perfMarginPct allows. A missing, zero or negative value takes
	// the default.
	PerfMarginMs int `json:"perfMarginMs"`
}

// defaults let a check grow by 10 percent or 50 milliseconds, whichever is
// larger.
var defaults = fileConfig{PerfMarginPct: 10, PerfMarginMs: 50}

// configSource is this file, whose doc comments describe each key.
//
//go:embed config.go
var configSource []byte
