package transformer

import (
	"strings"
)
// This makes sure punctuation are glued to the word before them (e.g , . ! ?)
func Punc(sentence string) string {
	//We have to convert everything to runes to pick them character by character
	runes := []rune(sentence)

	// we then use this to build the strings that is adding the runnes together
	var builder strings.Builder

	//Looping through the runes to identify the char for manipulations
	for i := 0; i < len(runes); i++ {

		// i want to identify the punctuations that i want to manipulate
		if isPunc(runes[i]) {

			// this is the runes that has been added so far and converted to a string
			strSoFar := builder.String()

			//Here i want to identify that the char that came before the punctuation is a space
			if len(strSoFar) > 0 && strSoFar[len(strSoFar)-1] == ' ' {

				//I deleted all the strings have done so far which included the space
				builder.Reset()

				//I returned the strings back but excluding the space
				builder.WriteString(strSoFar[:len(strSoFar)-1])
			}

			//then i add the punctuation after eliminating the space before
			builder.WriteRune(runes[i])

			//this code skips any punctuation that has another punctuation beside it
			if i+1 < len(runes) && isPunc(runes[i+1]) {
				continue
			}

			//this then add space after the punctuation
			if i+1 < len(runes) && runes[i+1] != ' ' {
				builder.WriteRune(' ')
			}

		} else {

			//this adds the rune when the runes[i] is not a punctuation
			builder.WriteRune(runes[i])
		}
	}

	final := strings.TrimSpace(builder.String())

	return final

}

// It checks if a character is a punctuation mark
func isPunc(r rune) bool {
	switch r {
	case '.', ',', '!', '?', ':':
		return true
	default:
		return false
	}
}

// This function fixes spacing around quoted words
func PuncQuote(sentence string) string {
	runes := []rune(sentence)

	var strBuilder strings.Builder

	isInQuote := false

	for i := 0; i < len(runes); i++ {

		char := runes[i]

		if char == '\'' {
			strBuilder.WriteRune(char)
			//if true it change to false, if false it change to true
			isInQuote = !isInQuote
			continue
		}

		if isInQuote && char == ' ' {

			if i > 0 && runes[i-1] == '\'' {
				continue
			}

			if i+1 < len(runes) && runes[i+1] == '\'' {
				continue
			}

		}

		strBuilder.WriteRune(char)

	}
	return strBuilder.String()
}
