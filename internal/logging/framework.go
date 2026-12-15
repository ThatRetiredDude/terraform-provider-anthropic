// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"os"
	"strings"
)

// frameworkLevelEnv sets the plugin framework's log level. When it names no
// level, the framework uses sdkLevelEnv, and TRACE when that names none either.
const (
	sdkLevelEnv       = "TF_LOG_SDK"
	frameworkLevelEnv = sdkLevelEnv + "_FRAMEWORK"
)

// CapFrameworkLevel keeps the plugin framework's own logs at DEBUG or quieter,
// even for a user who asks for TRACE. At TRACE the framework logs attribute
// values in plain text, sensitive and write-only ones included, and offers no
// way to mask them. Call it before serving.
func CapFrameworkLevel() error {
	level := logLevel(os.Getenv(frameworkLevelEnv))
	if level == "" {
		level = logLevel(os.Getenv(sdkLevelEnv))
	}
	if level != "" && level != "trace" {
		return nil
	}
	return os.Setenv(frameworkLevelEnv, "DEBUG")
}

// logLevel reads a level as the framework does: "" for a value it ignores.
func logLevel(value string) string {
	switch level := strings.ToLower(strings.TrimSpace(value)); level {
	case "trace", "debug", "info", "warn", "error", "off":
		return level
	}
	return ""
}
