package fileio

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// TestReadTextLine ελέγχει τις κανονικές περιπτώσεις
// ανάγνωσης γραμμών από ένα αρχείο.
func TestReadTextLine(t *testing.T) {
	tests := []struct {
		name    string
		content string
		index   int
		want    []string
	}{
		{
			name:    "reads first eight lines",
			content: "line1\nline2\nline3\nline4\nline5\nline6\nline7\nline8\nline9",
			index:   1,
			want: []string{
				"line1", "line2", "line3", "line4",
				"line5", "line6", "line7", "line8",
			},
		},
		{
			name:    "reads eight lines from middle",
			content: "line1\nline2\nline3\nline4\nline5\nline6\nline7\nline8\nline9\nline10\nline11",
			index:   3,
			want: []string{
				"line3", "line4", "line5", "line6",
				"line7", "line8", "line9", "line10",
			},
		},
		{
			name:    "reads remaining lines when fewer than eight exist",
			content: "line1\nline2\nline3\nline4\nline5",
			index:   3,
			want:    []string{"line3", "line4", "line5"},
		},
		{
			name:    "index after end of file",
			content: "line1\nline2\nline3",
			index:   10,
			want:    []string{},
		},
		{
			name:    "empty file",
			content: "",
			index:   1,
			want:    []string{},
		},
		{
			name:    "zero index",
			content: "line1\nline2\nline3\nline4\nline5\nline6\nline7\nline8\nline9",
			index:   0,
			want: []string{
				"line1", "line2", "line3", "line4",
				"line5", "line6", "line7",
			},
		},
		{
			name:    "negative index",
			content: "line1\nline2\nline3\nline4\nline5\nline6\nline7\nline8\nline9",
			index:   -2,
			want:    []string{"line1", "line2", "line3", "line4", "line5"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			fsys := fstest.MapFS{
				"input.txt": &fstest.MapFile{
					Data: []byte(tt.content),
				},
			}

			got, err := ReadTextLine(fsys, "input.txt", tt.index)

			if err != nil {
				t.Fatalf("ReadTextLine() unexpected error: %v", err)
			}

			if !equalStrings(got, tt.want) {
				t.Errorf(
					"ReadTextLine() = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}

// TestReadTextLine_FileDoesNotExist ελέγχει
// τη συμπεριφορά όταν το αρχείο δεν υπάρχει.
func TestReadTextLine_FileDoesNotExist(t *testing.T) {

	fsys := fstest.MapFS{}

	got, err := ReadTextLine(fsys, "missing.txt", 1)

	if err == nil {
		t.Fatal("expected an error for a missing file")
	}

	if got != nil {
		t.Errorf("expected nil result, got %#v", got)
	}
}

// TestReadTextLine_ReadError ελέγχει
// την περίπτωση σφάλματος κατά την ανάγνωση.
func TestReadTextLine_ReadError(t *testing.T) {

	readErr := errors.New("simulated read failure")

	fsys := errorFS{
		readErr: readErr,
	}

	got, err := ReadTextLine(fsys, "input.txt", 1)

	if err == nil {
		t.Fatal("expected an error when reading fails")
	}

	if !errors.Is(err, readErr) {
		t.Errorf(
			"expected error %v, got %v",
			readErr,
			err,
		)
	}

	if got != nil {
		t.Errorf("expected nil result, got %#v", got)
	}
}

// TestReadTextLine_LineExceedsScannerLimit ελέγχει
// αν η συνάρτηση αντιμετωπίζει σωστά μια γραμμή
// μεγαλύτερη από το μέγιστο buffer του Scanner.
func TestReadTextLine_LineExceedsScannerLimit(t *testing.T) {

	content := strings.Repeat("x", 1024*1024+1) + "\n"

	fsys := fstest.MapFS{
		"input.txt": &fstest.MapFile{
			Data: []byte(content),
		},
	}

	got, err := ReadTextLine(fsys, "input.txt", 1)

	if err == nil {
		t.Fatal("expected an error for a line larger than 1 MB")
	}

	if got != nil {
		t.Errorf("expected nil result, got %#v", got)
	}
}

// equalStrings συγκρίνει δύο slices από strings.
func equalStrings(a, b []string) bool {

	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// errorFS δημιουργεί ένα filesystem που προκαλεί
// σφάλμα κατά την ανάγνωση.
type errorFS struct {
	readErr error
}

func (e errorFS) Open(name string) (fs.File, error) {

	if name != "input.txt" {
		return nil, fs.ErrNotExist
	}

	memFS := fstest.MapFS{
		"input.txt": &fstest.MapFile{
			Data: []byte("test"),
		},
	}

	f, err := memFS.Open(name)

	if err != nil {
		return nil, err
	}

	return &errorFile{
		File:    f,
		readErr: e.readErr,
	}, nil
}

// errorFile ενσωματώνει ένα κανονικό fs.File
// και αντικαθιστά τη συμπεριφορά της Read().
type errorFile struct {
	fs.File
	readErr error
}

func (f *errorFile) Read([]byte) (int, error) {
	return 0, f.readErr
}
