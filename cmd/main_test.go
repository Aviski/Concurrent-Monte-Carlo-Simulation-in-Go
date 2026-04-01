package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateRunOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		options runOptions
		wantErr string
	}{
		{
			name: "benchmark png requires benchmark mode",
			options: runOptions{
				trials:       100,
				workers:      4,
				benchmarkPNG: "efficiency.png",
			},
			wantErr: "error: -benchmark-png requires -benchmark-workers",
		},
		{
			name: "zero trials rejected",
			options: runOptions{
				trials:  0,
				workers: 4,
			},
			wantErr: "error: -trials must be a positive integer",
		},
		{
			name: "negative trials rejected",
			options: runOptions{
				trials:  -5,
				workers: 4,
			},
			wantErr: "error: -trials must be a positive integer",
		},
		{
			name: "zero workers rejected in normal mode",
			options: runOptions{
				trials:  100,
				workers: 0,
			},
			wantErr: "error: -workers must be a positive integer",
		},
		{
			name: "negative workers rejected in normal mode",
			options: runOptions{
				trials:  100,
				workers: -2,
			},
			wantErr: "error: -workers must be a positive integer",
		},
		{
			name: "normal mode accepts valid options",
			options: runOptions{
				trials:  100,
				workers: 4,
			},
		},
		{
			name: "benchmark mode ignores workers requirement",
			options: runOptions{
				trials:           100,
				benchmarkWorkers: true,
			},
		},
		{
			name: "benchmark mode rejects histogram png",
			options: runOptions{
				trials:           100,
				benchmarkWorkers: true,
				histogram:        "results.png",
			},
			wantErr: "error: -histogram is only valid for normal simulation mode",
		},
		{
			name: "benchmark mode rejects terminal histogram",
			options: runOptions{
				trials:           100,
				benchmarkWorkers: true,
				printHistogram:   true,
			},
			wantErr: "error: -print-histogram is only valid for normal simulation mode",
		},
		{
			name: "benchmark mode rejects progress",
			options: runOptions{
				trials:           100,
				benchmarkWorkers: true,
				showProgress:     true,
			},
			wantErr: "error: -progress is only valid for normal simulation mode",
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			err := validateRunOptions(test.options)
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("validateRunOptions returned unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateRunOptions returned nil, want %q", test.wantErr)
			}
			if err.Error() != test.wantErr {
				t.Fatalf("validateRunOptions error = %q, want %q", err.Error(), test.wantErr)
			}
		})
	}
}

func TestCLISmokeRun(t *testing.T) {
	repoRoot := filepath.Join("..")
	cmd := exec.Command("go", "run", "./cmd", "-trials", "1000", "-workers", "4", "-seed", "42")
	cmd.Dir = repoRoot

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run failed: %v\noutput:\n%s", err, output)
	}

	text := string(output)
	for _, want := range []string{
		"Monte Carlo Simulation Results",
		"Trials: 1000",
		"Workers: 4",
		"Seed: 42",
		"Mean outcome:",
		"95% CI:",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("output missing %q\nfull output:\n%s", want, text)
		}
	}
}
