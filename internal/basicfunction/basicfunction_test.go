package basicfunction

import (
	"reflect"
	"testing"
)

// ==========================================
// Tests για τη ReadLetters
// ==========================================

func TestReadLetters(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []rune
	}{
		{
			name:     "Empty string",
			input:    "",
			expected: []rune{},
		},
		{
			name:     "Single character",
			input:    "A",
			expected: []rune{'A'},
		},
		{
			name:     "Simple word",
			input:    "Hello",
			expected: []rune{'H', 'e', 'l', 'l', 'o'},
		},
		{
			name:     "Word with spaces",
			input:    "Hello World",
			expected: []rune{'H', 'e', 'l', 'l', 'o', ' ', 'W', 'o', 'r', 'l', 'd'},
		},
		{
			name:     "Numbers",
			input:    "12345",
			expected: []rune{'1', '2', '3', '4', '5'},
		},
		{
			name:     "Special characters",
			input:    "!@#$%",
			expected: []rune{'!', '@', '#', '$', '%'},
		},
		{
			name:     "Mixed characters",
			input:    "Go123!",
			expected: []rune{'G', 'o', '1', '2', '3', '!'},
		},
		{
			name:     "Repeated characters",
			input:    "aaaa",
			expected: []rune{'a', 'a', 'a', 'a'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ReadLetters(tt.input)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf(
					"ReadLetters(%q) = %v, expected %v",
					tt.input,
					result,
					tt.expected,
				)
			}
		})
	}
}

// ==========================================
// Tests για τη AsciiToChar
// ==========================================

func TestAsciiToChar(t *testing.T) {
	result := AsciiToChar()

	// Test 1: Έλεγχος ότι ο χάρτης δεν είναι nil
	t.Run("Map is not nil", func(t *testing.T) {
		if result == nil {
			t.Fatal("AsciiToChar() returned nil map")
		}
	})

	// Test 2: Έλεγχος πλήθους στοιχείων
	t.Run("Map length", func(t *testing.T) {
		expectedLength := 136 - 32 + 1

		if len(result) != expectedLength {
			t.Errorf(
				"Map length = %d, expected %d",
				len(result),
				expectedLength,
			)
		}
	})

	// Test 3: Έλεγχος συγκεκριμένων αντιστοιχίσεων
	tests := []struct {
		name     string
		input    rune
		expected int
	}{
		{
			name:     "Space character",
			input:    ' ',
			expected: 32,
		},
		{
			name:     "Exclamation mark",
			input:    '!',
			expected: 33,
		},
		{
			name:     "Digit zero",
			input:    '0',
			expected: 48,
		},
		{
			name:     "Uppercase A",
			input:    'A',
			expected: 65,
		},
		{
			name:     "Lowercase a",
			input:    'a',
			expected: 97,
		},
		{
			name:     "Lowercase z",
			input:    'z',
			expected: 122,
		},
		{
			name:     "Last character",
			input:    rune(136),
			expected: 136,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, exists := result[tt.input]

			if !exists {
				t.Fatalf("Character %q does not exist in map", tt.input)
			}

			if value != tt.expected {
				t.Errorf(
					"AsciiToChar()[%q] = %d, expected %d",
					tt.input,
					value,
					tt.expected,
				)
			}
		})
	}
}

// Test 4: Έλεγχος όλων των αντιστοιχίσεων
func TestAsciiToCharAllValues(t *testing.T) {
	result := AsciiToChar()

	for i := 32; i <= 136; i++ {
		char := rune(i)
		value, exists := result[char]

		if !exists {
			t.Errorf("Missing character with ASCII value %d", i)
			continue
		}

		if value != i {
			t.Errorf(
				"Character %q has value %d, expected %d",
				char,
				value,
				i,
			)
		}
	}
}

// Test 5: Έλεγχος ότι δεν υπάρχουν χαρακτήρες εκτός ορίων
func TestAsciiToCharBoundaries(t *testing.T) {
	result := AsciiToChar()

	invalidCharacters := []rune{
		31,
		137,
		200,
	}

	for _, char := range invalidCharacters {
		t.Run(string(char), func(t *testing.T) {
			if _, exists := result[char]; exists {
				t.Errorf("Unexpected character %d found in map", char)
			}
		})
	}
}
