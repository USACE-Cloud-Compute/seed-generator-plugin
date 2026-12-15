package main

import (
	"log/slog"
	"os"
	"strings"

	"github.com/usace-cloud-compute/cc-go-sdk"
	"github.com/usace-cloud-compute/seed-generator/internal/actions"
)

var version = "dev"
var commit = "unknown"
var builddate = "unknown"

func main() {
	actions.InitLogger()
	slog.Info("Seed Generator", "version", version, "build", commit, "date", builddate)
	pm, err := cc.InitPluginManager()
	if err != nil {
		slog.Error("unable to initialize the CC plugin manager", "error", safeError(err), "exit_code", 1)
		os.Exit(1)
	}

	// Give the SDK's action lifecycle records the same context and threshold.
	pm.Logger.Logger = slog.Default()
	if err := pm.RunActions(); err != nil {
		slog.Error("Error running actions", "error", safeError(err), "exit_code", 1)
		os.Exit(1)
	}
	slog.Info("Finished")
}

// SDK errors can include signed URLs or credential values.
func safeError(err error) string {
	message := err.Error()
	lower := strings.ToLower(message)
	for _, marker := range []string{"://", "token", "secret", "password", "access_key", "authorization", "signature="} {
		if strings.Contains(lower, marker) {
			return "sensitive error details omitted"
		}
	}
	return message
}
