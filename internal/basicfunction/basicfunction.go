package basicfunction

import "fmt"

// Συναρτηση που θα διαβαζει το args[1] και θα διαβαζει ενα ενα τα γραμματα και θα επιστρεφει εναν πίνακα με τα γραμματα ενος string
func ReadLetters(s string) []rune {
	result := make([]rune, 0)
	for i := 0; i < len(s); i++ {
		result = append(result, rune(s[i]))
	}
	return result
}

//Συνάρτηση που τυπώνει τις γραμμες ενος πίνακα απο strings
func PrintStrArray(s []string) {
	for _, line := range s {
		fmt.Println(line)
	}
}

//Συνάρτηση που επιστέφει ενα Ascii Map που αντιστοιχεί τον Ascii χαρακτήρα στον αντίστοιχο Ascii Αριθμό
func AsciiToChar() map[rune]int {
	asciiMap := make(map[rune]int)
	i := ' '
	j := 32
	for {
		asciiMap[i] = j
		if j == 136 {
			break
		}
		i++
		j++
	}
	return asciiMap
}
