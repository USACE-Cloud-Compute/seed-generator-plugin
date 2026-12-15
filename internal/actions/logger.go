package actions

import (
	"log/slog"
	"os"

	"github.com/usace-cloud-compute/cc-go-sdk"
)

// InitLogger configures JSON output before the plugin manager reads its payload.
func InitLogger() {
	var level slog.Level
	if err := level.UnmarshalText([]byte(os.Getenv("CC_LOGGING_LEVEL"))); err != nil {
		level = slog.LevelInfo
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger.With(
		"plugin", "seed-generator-plugin",
		"event", os.Getenv(cc.CcEventIdentifier),
		"manifest", os.Getenv(cc.CcManifestId),
		"payload", os.Getenv(cc.CcPayloadId),
	))
}
