package fileio

import (
	"bufio"
	"fmt"
	"io/fs"
)

// 1. Διαβάζει το κείμενο από οποιοδήποτε fs.FS (δίσκος, embed, test FS)
func ReadTextLine(fsys fs.FS, filename string, index int) ([]string, error) {
	var asciiArray []string
	// Ανοίγουμε το αρχείο μέσω του fs.FS -> επιστρέφει fs.File
	var f fs.File
	f, err := fsys.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("αποτυχία ανοίγματος του %s: %w", filename, err)
	}
	// Κλείνουμε πάντα το αρχείο όταν τελειώσει η συνάρτηση
	defer f.Close()

	// 2. Τυλίγουμε το fs.File (που είναι io.Reader) σε bufio.Scanner με buffer
	scanner := bufio.NewScanner(f)

	// Προαιρετικό: ορίζουμε δικό μας αρχικό και μέγιστο buffer
	// (π.χ. χρήσιμο αν μια γραμμή είναι πολύ μεγάλη)
	buf := make([]byte, 0, 64*1024) // 64 KB
	scanner.Buffer(buf, 1024*1024)  // μέγιστο 1 MB ανά γραμμή

	lineNumber := 0
	// 3. Διαβάζουμε μία γραμμή τη φορά
	for scanner.Scan() {
		lineNumber++

		if lineNumber >= index && lineNumber <= index+7 {
			line := scanner.Text()
			asciiArray = append(asciiArray, line)
		}

	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("σφάλμα ανάγνωσης του %s: %w", filename, err)
	}

	return asciiArray, err
}
