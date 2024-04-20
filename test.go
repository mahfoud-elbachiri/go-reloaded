package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

/*
func deleter(input []string) []string {

	for i, str := range input {

		if str == "(hex)" {

			input[i] = strings.ReplaceAll(str, "(hex)", "")
			input = append(input)

		}

	}

	return input
}
*/
func main() {

	var word []string

	file1 := os.Args[1]
	//file2 := os.Args[2]

	content, err := os.ReadFile(file1)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	word = strings.Fields(string(content))

	fmt.Println(word)

	for i := 0; i < len(word); i++ {

		if word[i] == "(hex)" {

			// Convert hexadecimal string to decimal integer
			decimalInt, _ := strconv.ParseInt(word[i-1], 16, 64)

			word[i-1] = strconv.Itoa(int(decimalInt))
			word = append(word[:i], word[i+1:]...)

		}

		if word[i] == "(bin)" {

			// Converting binary string to decimal
			decimal, _ := strconv.ParseInt(word[i-1], 2, 64)

			word[i-1] = strconv.Itoa(int(decimal))
			word = append(word[:i], word[i+1:]...)
		}

		if word[i] == "(up)" {

			word[i-1] = strings.ToUpper(word[i-1])
			word = append(word[:i], word[i+1:]...)

		}

		if word[i] == "(low)" {

			word[i-1] = strings.ToLower(word[i-1])
			word = append(word[:i], word[i+1:]...)

		}

		if word[i] == "(cap)" {

			word[i-1] = strings.Title(word[i-1])
			word = append(word[:i], word[i+1:]...)

		}

		if word[i] == "(cap," {

			word[i-1] = strings.Title(word[i-1])
			word = append(word[:i], word[i+1:]...)

		}
	}

	fmt.Println(word)

}
