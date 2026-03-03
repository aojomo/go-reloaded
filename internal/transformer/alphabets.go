package transformer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func Up(sentence string) string {
	newSlice := strings.Split(sentence, " ")

	for i := 0; i < len(newSlice); i++ {

		if newSlice[i] == "(up)" && i > 0 {
			newSlice[i-1] = strings.ToUpper(newSlice[i-1])
			newSlice = append(newSlice[:i], newSlice[i+1:]...)
		} else if newSlice[i] == "(up," && i > 0 {
			wor := newSlice[i+1]
			word := strings.TrimRight(wor, ")")

			n, err := strconv.Atoi(word)
			if err != nil {
				fmt.Println(err)
			}

			for j := 1; j <= n; j++ {
				newSlice[i-j] = strings.ToUpper(newSlice[i-j])
			}
			newSlice = append(newSlice[:i], newSlice[i+2:]...)

		}

	}

	return strings.Join(newSlice, " ")
}

func Low(sentence string) string {

	newSlice := strings.Split(sentence, " ")

	for i := 0; i < len(newSlice); i++ {

		if newSlice[i] == "(low)" && i > 0 {
			newSlice[i-1] = strings.ToLower(newSlice[i-1])
			newSlice = append(newSlice[:i], newSlice[i+1:]...)
		} else if newSlice[i] == "(low," && i > 0 {

			word := newSlice[i+1]
			wor := strings.TrimRight(word, ")")

			n, err := strconv.Atoi(wor)

			if err != nil {
				fmt.Println(err)
			}

			for j := 1; j <= n; j++ {
				newSlice[i-j] = strings.ToLower(newSlice[i-j])
			}
			newSlice = append(newSlice[:i], newSlice[i+2:]...)

		}

	}
	return strings.Join(newSlice, " ")
}

func Cap(sentence string) string {

	newSlice := strings.Split(sentence, " ")

	for i := 0; i < len(newSlice); i++ {

		if newSlice[i] == "(cap)" && i > 0 {
			newSlice[i-1] = cap(newSlice[i-1])
			newSlice = append(newSlice[:i], newSlice[i+1:]...)
		} else if newSlice[i] == "(cap," && i > 0 {

			word := newSlice[i+1]
			wor := strings.TrimRight(word, ")")

			n, err := strconv.Atoi(wor)

			if err != nil {
				fmt.Println(err)
			}

			for j := 1; j <= n; j++ {
				newSlice[i-j] = cap(newSlice[i-j])
			}
			newSlice = append(newSlice[:i], newSlice[i+2:]...)

		}

	}
	return strings.Join(newSlice, " ")
}

func cap(word string) string {
	if len(word) == 0 {
		return word
	}

	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])

	return string(runes)
}

// func Upp(sentence string) string {
// 	words := strings.Split(sentence, " ")

// 	for i := 0; i < len(words); i++ {
// 		// Handle "(up)"
// 		if words[i] == "(up)" && i > 0 {
// 			words[i-1] = strings.ToUpper(words[i-1])
// 			words = append(words[:i], words[i+1:]...)
// 			i-- // Step back to account for the removed element
// 		} else if strings.HasPrefix(words[i], "(up,") && i > 0 {
// 			// Handle "(up, n)"
// 			// Clean the number from "(up, 2)" -> "2"
// 			numStr := strings.TrimRight(words[i+1], ")")
// 			n, _ := strconv.Atoi(numStr)

// 			// Apply Uppercase to 'n' previous words
// 			for j := 1; j <= n; j++ {
// 				if i-j >= 0 {
// 					words[i-j] = strings.ToUpper(words[i-j])
// 				}
// 			}

// 			// Remove both the "(up," and the "n)" elements
// 			words = append(words[:i], words[i+2:]...)
// 			i--
// 		}
// 	}

// 	return strings.Join(words, " ")
// }
