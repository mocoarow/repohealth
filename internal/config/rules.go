package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-playground/validator/v10"
)

const (
	// ExcludeKey is the path of the exclude setting in repohealth.yml.
	ExcludeKey = "exclude"
	// CoverageExemptKey is the path of the coverageExempt setting in repohealth.yml.
	CoverageExemptKey = "ratchet.coverageExempt"
)

// Ratchet holds the limits a change must not make worse.
type Ratchet struct {
	CognitThreshold int `validate:"gte=1" yaml:"cognitThreshold"`
	GoLineThreshold int `validate:"gte=1" yaml:"goLineThreshold"`
	TSLineThreshold int `validate:"gte=1" yaml:"tsLineThreshold"`
	// CoverageFloor is a percentage from 0 to 100.
	CoverageFloor float64 `validate:"gte=0,lte=100" yaml:"coverageFloor"`
	// CoverageExempt are globs over package directories that the coverage floor does not apply to.
	CoverageExempt []string `validate:"dive,required" yaml:"coverageExempt"`
	// Approvers are the logins that may accept findings; none means findings are never accepted.
	Approvers []string `validate:"dive,required" yaml:"approvers"`
	// TestWeakening turns on the check for weakened tests.
	TestWeakening bool `yaml:"testWeakening"`
}

// Exempt reports whether the package directory dir matches a coverageExempt pattern.
func (r Ratchet) Exempt(dir string) bool {
	return matchAny(r.CoverageExempt, dir)
}

// Rules is the part of the configuration that does not depend on the files being measured.
type Rules struct {
	Exclude []string `validate:"dive,required" yaml:"exclude"`
	Ratchet *Ratchet `yaml:"ratchet"`
}

// LoadRules reads the exclude and ratchet settings at path without checking that areas exist.
func LoadRules(path string) (Rules, error) {
	var rules Rules

	err := withRoot(path, func(root *os.Root, _ string) error {
		cfg, err := decode(root, filepath.Base(path))
		if err != nil {
			return err
		}

		rules = Rules{Exclude: cfg.Exclude, Ratchet: cfg.Ratchet}

		return validateRules(rules)
	})
	if err != nil {
		return Rules{}, fmt.Errorf("load rules %s: %w", path, err)
	}

	return rules, nil
}

func validateRules(rules Rules) error {
	v := validator.New()
	v.RegisterTagNameFunc(yamlName)

	if err := v.Struct(rules); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrInvalidConfig, ErrInvalidField, err)
	}

	errs := validatePatterns(ExcludeKey, rules.Exclude)
	errs = append(errs, validateRatchet(rules.Ratchet)...)

	if len(errs) > 0 {
		return fmt.Errorf("%w: %w", ErrInvalidConfig, errors.Join(errs...))
	}

	return nil
}

func validateRatchet(r *Ratchet) []error {
	if r == nil {
		return nil
	}

	return validatePatterns(CoverageExemptKey, r.CoverageExempt)
}
