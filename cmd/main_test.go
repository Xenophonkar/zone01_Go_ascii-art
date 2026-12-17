package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMainIntegration(t *testing.T) {

	// Παίρνουμε τον φάκελο του project
	projectDir, err := filepath.Abs(".")

	if err != nil {
		t.Fatal(err)
	}

	// Δημιουργία προσωρινού εκτελέσιμου
	tempDir := t.TempDir()

	executable := filepath.Join(tempDir, "ascii-art-test")

	if runtime.GOOS == "windows" {
		executable += ".exe"
	}

	// Build του πραγματικού προγράμματος
	build := exec.Command("go", "build", "-o", executable, ".")

	build.Dir = projectDir

	output, err := build.CombinedOutput()

	if err != nil {
		t.Fatalf("Build failed: %v\n%s", err, output)
	}

	// Βοηθητική συνάρτηση εκτέλεσης
	runProgram := func(args ...string) (string, error) {

		cmd := exec.Command(executable, args...)

		// Χρησιμοποιούμε τον ίδιο working directory
		// ώστε να λειτουργεί σωστά το os.DirFS("..")
		cmd.Dir = projectDir

		output, err := cmd.CombinedOutput()

		return string(output), err
	}

	tests := []struct {
		name          string
		args          []string
		wantError     bool
		expectedError string
	}{
		{
			name:      "Standard banner",
			args:      []string{"Hello"},
			wantError: false,
		},
		{
			name:      "Shadow banner",
			args:      []string{"Hello", "shadow"},
			wantError: false,
		},
		{
			name:      "Tinkertoy banner",
			args:      []string{"Hello", "tinkertoy"},
			wantError: false,
		},
		{
			name:      "Standard banner explicitly",
			args:      []string{"Hello", "standard"},
			wantError: false,
		},
		{
			name:      "Uppercase input",
			args:      []string{"HELLO"},
			wantError: false,
		},
		{
			name:      "Mixed uppercase and lowercase",
			args:      []string{"HeLLo"},
			wantError: false,
		},
		{
			name:      "Input with numbers",
			args:      []string{"Hello123"},
			wantError: false,
		},
		{
			name:      "Input with spaces",
			args:      []string{"Hello World"},
			wantError: false,
		},
		{
			name:      "Input with punctuation",
			args:      []string{"Hello!"},
			wantError: false,
		},
		{
			name:      "Empty input",
			args:      []string{""},
			wantError: false,
		},
		{
			name:          "Greek characters",
			args:          []string{"Καλημέρα"},
			wantError:     true,
			expectedError: "Δώσατε λάθος χαρακτήρες",
		},
		{
			name:          "Emoji",
			args:          []string{"Hello😀"},
			wantError:     true,
			expectedError: "Δώσατε λάθος χαρακτήρες",
		},
		{
			name:          "Unicode character",
			args:          []string{"Ω"},
			wantError:     true,
			expectedError: "Δώσατε λάθος χαρακτήρες",
		},
		{
			name:          "Unknown banner",
			args:          []string{"Hello", "unknown"},
			wantError:     true,
			expectedError: "Άγνωστο banner",
		},
		{
			name:          "Missing arguments",
			args:          []string{},
			wantError:     true,
			expectedError: "Πρέπει να δώσετε κείμενο",
		},
		{
			name:          "Too many arguments",
			args:          []string{"Hello", "standard", "extra"},
			wantError:     true,
			expectedError: "περισσότερα arguments",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			output, err := runProgram(tt.args...)

			if tt.wantError {

				// Έλεγχος exit code
				if err == nil {
					t.Fatalf(
						"Expected error but program exited successfully.\nOutput: %s",
						output,
					)
				}

				// Έλεγχος μηνύματος λάθους
				if !strings.Contains(output, tt.expectedError) {
					t.Errorf(
						"Expected error %q, got %q",
						tt.expectedError,
						output,
					)
				}

				return
			}

			// Έλεγχος επιτυχούς εκτέλεσης
			if err != nil {
				t.Fatalf(
					"Unexpected error: %v\nOutput: %s",
					err,
					output,
				)
			}

			// Έλεγχος ότι εμφανίστηκαν 8 γραμμές
			lines := strings.Split(
				strings.TrimSuffix(output, "\n"),
				"\n",
			)

			if len(lines) != 8 {
				t.Errorf(
					"Expected 8 lines, got %d",
					len(lines),
				)
			}

			// Έλεγχος ότι η έξοδος δεν είναι κενή
			// εκτός από την περίπτωση empty input
			if tt.args[0] != "" && strings.TrimSpace(output) == "" {
				t.Error("Expected ASCII Art but output was empty")
			}
		})
	}
}
