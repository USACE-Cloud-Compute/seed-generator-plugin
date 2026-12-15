package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestExamples(t *testing.T) {
	if os.Getenv("SEED_EXAMPLE_CHILD") == "1" {
		main()
		os.Exit(0)
	}
	image := os.Getenv("SEED_TEST_IMAGE")
	for _, tc := range []struct{ action, output string }{
		{"block-generation", "block-generation.json"},
		{"block-generation-fixed-length", "block-generation-fixed-length.json"},
		{"block-all-seed-generation", "block-all-seed-generation.json"},
		{"block-event-seed-generation", "block-event-seed-generation-1.json"},
		{"realization-seed-generation", "realization-seed-generation-1.json"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			want := compactJSON(t, filepath.Join("testdata", "golden", tc.output))
			for run := 1; run <= 2; run++ {
				// Never reuse an earlier run's outputs or write to the user's examples.
				root := t.TempDir()
				cmd := exampleCommand(t, image, root, tc.action)
				if log, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("run %d: %v\n%s", run, err, log)
				}
				got := compactJSON(t, filepath.Join(root, "output", tc.output))
				if !bytes.Equal(got, want) {
					t.Fatalf("run %d differs from baseline\ngot  %s\nwant %s", run, got, want)
				}
			}
		})
	}
}

func exampleCommand(t *testing.T, image, root, action string) *exec.Cmd {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancel)
	output := filepath.Join(root, "output")
	if err := os.Mkdir(output, 0755); err != nil {
		t.Fatal(err)
	}
	if image != "" {
		// Only the isolated output directory needs to be writable by UID 65532.
		if err := os.Chmod(output, 0777); err != nil {
			t.Fatal(err)
		}
		examples, err := filepath.Abs("examples")
		if err != nil {
			t.Fatal(err)
		}
		return exec.CommandContext(ctx, "docker", "run", "--rm", "--network=none",
			"--env-file", "examples/.env-mnt", "-e", "CC_PAYLOAD_ID="+action,
			"-v", examples+":/model:ro", "-v", output+":/model/output", image)
	}

	if err := os.CopyFS(filepath.Join(root, "inputs"), os.DirFS("examples/inputs")); err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(filepath.Join("examples", action, "payload"))
	if err != nil {
		t.Fatal(err)
	}
	// Map the container's absolute mount point to the native temporary directory.
	path, err := json.Marshal(filepath.ToSlash(root))
	if err != nil {
		t.Fatal(err)
	}
	payload = bytes.ReplaceAll(payload, []byte(`"/model"`), path)
	if err := os.Mkdir(filepath.Join(root, action), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, action, "payload"), payload, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestExamples$")
	cmd.Env = append(os.Environ(), "SEED_EXAMPLE_CHILD=1", "CC_STORE_TYPE=FS",
		"CC_FSB_ROOT_PATH="+root, "CC_PAYLOAD_ID="+action, "CC_EVENT_IDENTIFIER=1")
	return cmd
}

// Ignore JSON whitespace while keeping every digit of the 64-bit seeds.
func compactJSON(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, data); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return buf.Bytes()
}
