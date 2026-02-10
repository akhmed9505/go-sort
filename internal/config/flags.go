package config

import (
	"fmt"

	"github.com/spf13/pflag"
)

// Config содержит настройки сортировки.
type Config struct {
	Column        int
	Delimiter     string
	Numeric       bool
	HumanNumeric  bool
	Month         bool
	Reverse       bool
	Unique        bool
	IgnoreTrailWS bool
	Check         bool
	File          string
}

// ParseFlags парсит флаги и возвращает Config.
func ParseFlags() (*Config, error) {
	var cfg Config

	pflag.IntVarP(&cfg.Column, "key", "k", 0, "Sort by column N (1..N), delimiter is tab by default")
	pflag.StringVarP(&cfg.Delimiter, "field-separator", "t", "\t", "Field separator")
	pflag.BoolVarP(&cfg.Numeric, "numeric", "n", false, "Numeric sort")
	pflag.BoolVarP(&cfg.Reverse, "reverse", "r", false, "Reverse order")
	pflag.BoolVarP(&cfg.Unique, "unique", "u", false, "Output only unique lines")
	pflag.BoolVarP(&cfg.Month, "month", "M", false, "Sort by month name (Jan, Feb … Dec)")
	pflag.BoolVarP(&cfg.IgnoreTrailWS, "ignore-trailing-blanks", "b", false, "Ignore trailing blanks")
	pflag.BoolVarP(&cfg.Check, "check", "c", false, "Check whether the input is sorted")
	pflag.BoolVarP(&cfg.HumanNumeric, "human-numeric", "h", false, "Numeric sort with suffixes (K, M, G...)")

	pflag.Parse()

	if cfg.Column < 0 {
		return nil, fmt.Errorf("-k must be >= 1, got %d", cfg.Column)
	}

	args := pflag.Args()
	if len(args) > 0 {
		cfg.File = args[0]
	}

	return &cfg, nil
}
