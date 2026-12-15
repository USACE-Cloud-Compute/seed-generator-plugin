package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Run the real entry point in a child so fatal exits and both output streams are tested.
func TestPluginLogs(t *testing.T) {
	if os.Getenv("SEED_LOG_TEST_CHILD") == "1" {
		main()
		os.Exit(0)
	}
	for _, tc := range []struct {
		name, payload, level string
		exit                 int
		messages             []string
	}{
		{"success", `{"actions":[]}`, "", 0, []string{"Seed Generator", "Finished"}},
		{"missing payload", "", "ERROR", 1, []string{"unable to initialize the CC plugin manager"}},
		{"malformed payload", `{"actions":`, "ERROR", 1, []string{"unable to initialize the CC plugin manager"}},
		{"unsupported store", `{"stores":[{"name":"missing","store_type":"UNKNOWN"}]}`, "ERROR", 1, []string{"unable to initialize the CC plugin manager"}},
		{"missing input", `{"actions":[{"name":"realization-seed-generation"}],"outputs":[{"name":"seeds"}]}`, "ERROR", 1, []string{"Error running actions"}},
		{"missing attribute", `{"actions":[{"name":"block-generation"}]}`, "WARN", 1, []string{"Error running actions"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.payload != "" {
				if err := os.WriteFile(filepath.Join(root, "payload"), []byte(tc.payload), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestPluginLogs$")
			cmd.Env = append(os.Environ(), "SEED_LOG_TEST_CHILD=1", "CC_STORE_TYPE=FS",
				"CC_FSB_ROOT_PATH="+root, "CC_PAYLOAD_ID=", "CC_EVENT_IDENTIFIER=7", "CC_LOGGING_LEVEL="+tc.level)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.exit || stderr.Len() != 0 {
				t.Fatalf("unexpected process result: %v, stdout %s, stderr %s", err, out, &stderr)
			}
			lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
			if len(lines) != len(tc.messages) {
				t.Fatalf("unexpected records: %s", out)
			}
			for i, line := range lines {
				var record map[string]any
				if err := json.Unmarshal(line, &record); err != nil {
					t.Fatal(err)
				}
				if record["msg"] != tc.messages[i] || record["plugin"] != "seed-generator-plugin" || record["event"] != "7" {
					t.Errorf("unexpected log: %s", line)
				}
				if tc.exit != 0 && (record["level"] != "ERROR" || record["exit_code"] != float64(tc.exit) || record["error"] == nil) {
					t.Errorf("missing failure details: %s", line)
				}
				if i == 0 && tc.exit == 0 {
					for _, key := range []string{"version", "build", "date"} {
						if record[key] == nil {
							t.Errorf("missing %s: %s", key, line)
						}
					}
				}
			}
		})
	}
}
