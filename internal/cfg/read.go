// Copyright (c) 2026 Andrey Senov
// SPDX-License-Identifier: Apache-2.0

package cfg

import (
	"fmt"
	"os"

	"github.com/a8m/envsubst"
	"github.com/caarlos0/env/v11"
	"gopkg.in/yaml.v3"
)

func ReadEnv() (Config, error) {
	return ReadEnvToTarget(Default())
}

func ReadEnvToTarget(target Config) (Config, error) {
	if err := env.Parse(&target); err != nil {
		return Config{}, err
	}

	return target, nil
}

func ReadFile(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	substituted, err := envsubst.Bytes(b)
	if err != nil {
		return Config{}, fmt.Errorf("failed to substitute environment variables in %s: %w", path, err)
	}

	config := Default()
	if err := yaml.Unmarshal(substituted, &config); err != nil {
		return Config{}, fmt.Errorf("failed to parse %s: %w", path, err)
	}

	return config, nil
}
