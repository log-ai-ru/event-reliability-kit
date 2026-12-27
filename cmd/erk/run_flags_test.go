package main

import "testing"

func TestParseRunFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
		check   func(t *testing.T, flags runFlags)
	}{
		{
			name: "defaults",
			args: []string{"--suite", "suite.json"},
			check: func(t *testing.T, flags runFlags) {
				if flags.outputDir != "./erk-results" ||
					flags.format != "json,markdown" ||
					flags.seedSet {
					t.Fatalf("unexpected defaults: %+v", flags)
				}
			},
		},
		{
			name: "all flags",
			args: []string{
				"--suite", "suite.json",
				"--output-dir", "results",
				"--format", "json",
				"--seed", "42",
				"--allow-external",
				"--confirm-external",
			},
			check: func(t *testing.T, flags runFlags) {
				if flags.seed != 42 || !flags.seedSet ||
					!flags.allowExternal || !flags.confirmExternal ||
					flags.outputDir != "results" || flags.format != "json" {
					t.Fatalf("unexpected flags: %+v", flags)
				}
			},
		},
		{
			name:    "missing suite",
			args:    nil,
			wantErr: true,
		},
		{
			name:    "duplicate suite",
			args:    []string{"--suite", "a.json", "--suite", "b.json"},
			wantErr: true,
		},
		{
			name:    "missing value",
			args:    []string{"--suite"},
			wantErr: true,
		},
		{
			name:    "invalid seed",
			args:    []string{"--suite", "suite.json", "--seed", "-1"},
			wantErr: true,
		},
		{
			name:    "unknown flag",
			args:    []string{"--suite", "suite.json", "--unsafe"},
			wantErr: true,
		},
		{
			name:    "confirmation without external permission",
			args:    []string{"--suite", "suite.json", "--confirm-external"},
			wantErr: true,
		},
		{
			name:    "invalid format",
			args:    []string{"--suite", "suite.json", "--format", "yaml"},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			flags, err := parseRunFlags(test.args)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseRunFlags() error = %v, wantErr %v", err, test.wantErr)
			}
			if err == nil && test.check != nil {
				test.check(t, flags)
			}
		})
	}
}
