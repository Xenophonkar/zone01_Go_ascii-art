package main

import (
	"fmt"
	"os"
	"strings"

	"ascii-art/internal/basicfunction"
	"ascii-art/internal/fileio"
)

func main() {

	// Έλεγχος arguments
	if len(os.Args) < 2 {
		fmt.Println("Error: Πρέπει να δώσετε κείμενο.")
		os.Exit(1)
	}

	if len(os.Args) > 3 {
		fmt.Println("Error: Δώσατε περισσότερα arguments.")
		os.Exit(1)
	}

	// Χρησιμοποιούμε τον τρέχοντα φάκελο ως fs.FS
	currentFS := os.DirFS("..")
	//   index δινεται χειροκίνητα εδώ αλλά στην συνέχεια είναι το index=(ASCii -32)*9+1

	asciiMap := basicfunction.AsciiToChar()

	// ΔΟΚΙΜΑΣΤΙΚΟΣ ΠΙΝΑΚΑΣ
	// testPinakas := []rune{'h', 'e', 'l', 'l', 'o', ' ', 'T', 'h', 'e', 'r', 'e'}
	result := make([]string, 8)
	inputString := os.Args[1]

	// Έλεγχος Unicode χαρακτήρων
	for _, char := range inputString {
		if char > 127 {
			fmt.Println("Error: Δώσατε λάθος χαρακτήρες.")
			os.Exit(1)
		}
	}

	bannerName := ""
	if len(os.Args) < 3 {
		bannerName = "Standard.txt"
	} else if len(os.Args) == 3 {
		switch strings.ToLower(os.Args[2]) {
		case "shadow":
			bannerName = "Shadow.txt"
		case "tinkertoy":
			bannerName = "Tinkertoy.txt"
		case "standard":
			bannerName = "Standard.txt"
		default:
			fmt.Println("Error: Άγνωστο banner.")
			os.Exit(1)
		}
	}

	charactersOfString := basicfunction.ReadLetters(inputString)
	previousWasNewline := false

	for i := 0; i < len(charactersOfString); i++ {

		if charactersOfString[i] == '\\' &&
			i+1 < len(charactersOfString) &&
			charactersOfString[i+1] == 'n' {

			if previousWasNewline {
				fmt.Println()
			} else {
				basicfunction.PrintStrArray(result)

				for j := 0; j < len(result); j++ {
					result[j] = ""
				}
			}

			previousWasNewline = true
			i++
			continue
		}

		previousWasNewline = false

		text, err := fileio.ReadTextLine(currentFS, bannerName, ((asciiMap[charactersOfString[i]])-32)*9+1)
		if err != nil {
			fmt.Println("Σφάλμα:", err)
			return
		}
		for j := 0; j < len(text); j++ {
			result[j] += text[j]
		}
	}

	// Διαβασμα Στηλών Τερμιναλ
	basicfunction.PrintStrArray(result)

}
