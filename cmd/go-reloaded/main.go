package main

import (
	"fmt"
	"go-reloaded/internal/transformer"
	"os"
)

func main() {
	originalText := os.Args[1]
	convertedText := os.Args[2]

	content, err := os.ReadFile(originalText)

	if err != nil {
		fmt.Printf("Error reading file %v", err)
		return
	}

	original := string(content)

	converted := transformer.Transformer(original)

	err = os.WriteFile(convertedText, []byte(converted), 0644)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(converted)
}
