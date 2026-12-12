package cli

import (
	"fmt"
	"io"

	"github.com/mocoarow/repohealth/internal/config"
)

func loadConfig(path string, stderr io.Writer) (config.Config, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return config.Config{}, fmt.Errorf("load config: %w", err)
	}

	if err := writeApproversWarning(stderr, path, cfg.Ratchet); err != nil {
		return config.Config{}, err
	}

	return cfg, nil
}

func loadRules(path string, stderr io.Writer) (config.Rules, error) {
	rules, err := config.LoadRules(path)
	if err != nil {
		return config.Rules{}, fmt.Errorf("load rules: %w", err)
	}

	if err := writeApproversWarning(stderr, path, rules.Ratchet); err != nil {
		return config.Rules{}, err
	}

	return rules, nil
}
