package main

import "strings"

func esPalindromo(text string) string {
	var textReversed string

	for i := len(text) - 1; i >= 0; i-- {
		textReversed += string(text[i])
	}

	text = strings.ToLower(text)
	textReversed = strings.ToLower(textReversed)

	if text == textReversed {
		return "es palindromo"
	} else {
		return "no es palindromo"
	}
}

func main() {
	slice := []string{"Go", "Python", "JavaScript"}

	for i := range slice {
		println(i)
	}

	println(esPalindromo("Ama"))

}
