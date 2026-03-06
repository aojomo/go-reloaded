package transformer

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)


// hexadecimal (base-16) (X 16)
func Hexadecimal(sentence string) string {
	newSlice := strings.Split(sentence, " ")

	for i := 0; i < len(newSlice); i++ {
		if newSlice[i] == "(hex)" && i > 0 {

			//this code converts the value into integer (16 - hexadecimal, 64 - bit size)
			value, err := strconv.ParseInt(newSlice[i-1], 16, 64)
			if err != nil {
				fmt.Println(err)
				continue
			}
			newSlice[i-1] = fmt.Sprintf("%d", value)
			newSlice = append(newSlice[:i], newSlice[i+1:]...)
		}
	}

	return strings.Join(newSlice, " ")
}

func Binary(sentence string) string {
	newSlice := strings.Split(sentence, " ")

	for i := 0; i < len(newSlice); i++ {
		if newSlice[i] == "(bin)" && i > 0 {
			value, err := strconv.ParseInt(newSlice[i-1], 2, 64)
			if err != nil {
				fmt.Println(err)
				continue
			}

			newSlice[i-1] = fmt.Sprintf("%d", value)
			newSlice = append(newSlice[:i], newSlice[i+1:]...)
		}
	}
	return strings.Join(newSlice, " ")
}

// converts number written in hex to decimal
func newWay(sentence string) {
	//Converted to slice
	newSentence := strings.Split(string(sentence), " ")

	//Loop through the slice to maniulate
	for i := 0; i < len(newSentence); i++ {
		if newSentence[i] == "(hex)" && i > 0 {
			value, err := strconv.ParseInt(newSentence[i-1], 16, 64)
			if err != nil {
				fmt.Println(err)
				continue
			}
			newSentence[i-1] = fmt.Sprintf("%d", value)
			newSentence = append(newSentence[:i], newSentence[i+1:]...)
		}
	}
	//Converted to a string
	finalSentence := strings.Join(newSentence, " ")
	fmt.Println(finalSentence)

}

//hexadecimal into a normal decimal number. func oldway, numbr already in hexadecimal before converting to decimal number
func oldWay(sentence string) {

	marker := "(hex)"

	index := strings.Index(sentence, marker)

	for index != -1 {

		partSentence := sentence[:index]
		otherSentence2 := sentence[(index + 5):]

		partSentence = strings.TrimSpace(partSentence)
		onlyWordIndex := strings.LastIndex(partSentence, " ")

		onlyWord := partSentence[onlyWordIndex:]
		partSentence = partSentence[:(onlyWordIndex + 1)]

		onlyWord = strings.TrimSpace(onlyWord)

		var summ float64
		len := len(onlyWord) - 1
		for _, ch := range onlyWord {
			word := string(ch)
			new := math.Pow(16, float64(len))
			sum := new * float64(hexdec(word))
			summ += sum
			len -= 1
		}

		ans := strconv.FormatFloat(summ, 'f', -1, 64)

		sentence = partSentence + ans + otherSentence2
		index = strings.Index(sentence, marker)
	}
}
func hexdec(hex string) int {
	var num int

	switch hex {
	case "0":
		num = 0
	case "1":
		num = 1
	case "2":
		num = 2
	case "3":
		num = 3
	case "4":
		num = 4
	case "5":
		num = 5
	case "6":
		num = 6
	case "7":
		num = 7
	case "8":
		num = 8
	case "9":
		num = 9
	case "A":
		num = 10
	case "B":
		num = 11
	case "C":
		num = 12
	case "D":
		num = 13
	case "E":
		num = 14
	case "F":
		num = 15
	default:
		num = -1
	}
	return num
}
