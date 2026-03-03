package transformer

import (
	"strings"
)

func Vowels(sentence string) string {

	newSlice := strings.Split(sentence, " ")

	for i := 0; i < len(newSlice); i++ {
		if isVowel(firstAlphabet(newSlice[i])) && len(newSlice[i]) > 2 {

			if newSlice[i-1] == "a" {
				 newSlice[i -1] = "an"
			}
			if newSlice[i-1] == "A" {
				 newSlice[i -1] = "An"
			}
		}

	}
	return strings.Join(newSlice, " ")
}

func isVowel(c byte) bool {
	switch c {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	default:
		return false
	}
}

func firstAlphabet(word string) byte {
	return word[0]
}
