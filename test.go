package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func deleter(input string) string {

	var output string
	for i := 0; i < len(input)-1; i++ {

		if input[i] >= '0' && input[i] <= '9' {
			output = output + string(input[i])
		}
	}

	return output
}

func ispunctuations(s string) bool {
	res := false
	puncts := ".,!?:;"

	for i := 0; i < len(s); i++ {

		for j := 0; j < len(puncts); j++ {

			if s[i] == puncts[j] {
				res = true
				break
			}

		}
	}

	return res
}

func main() {

	strd := ""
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

			stringnum := deleter(word[i+1])
			num, _ := strconv.Atoi(stringnum)

			for j := i - num; j < i; j++ {
				word[j] = strings.Title(word[j])
			}

			word = append(word[:i], word[i+2:]...)

		}
		if word[i] == "(low," {

			stringnum := deleter(word[i+1])
			num, _ := strconv.Atoi(stringnum)

			for j := i - num; j < i; j++ {
				word[j] = strings.ToLower(word[j])
			}

			word = append(word[:i], word[i+2:]...)

		}
		if word[i] == "(up," {

			stringnum := deleter(word[i+1])
			num, _ := strconv.Atoi(stringnum)

			for j := i - num; j < i; j++ {
				word[j] = strings.ToUpper(word[j])
			}

			word = append(word[:i], word[i+2:]...)

		}

		//puncts := ".,!?:;"

		if ispunctuations(word[i]) {

			for _, w := range word[i] {

				if ispunctuations(string(w)) {
					if i-1 >= 0 {

						word[i-1] = word[i-1] + string(w)
						temp := word[i]
						//fmt.Println(temp)
						temp = temp[1:]
						word[i] = temp
					}
				}

				/*
					if !ispunctuations(word[i-1]) {

						word[i-1] = " " + word[i-1]

					}

				*/
			}

		}

	}

	result := strings.Join(word, " ")

	r := len(word) - 1

	word = append(word[:r-1], word[r+1:]...)

	fmt.Println(word)

	//for strings.Contains(oujda, "  ") {
	//	strd = strings.ReplaceAll(oujda, "  ", " ")
	//}

	for strings.Contains(result, "  ") {

		result = strings.ReplaceAll(result, "  ", " ")

	}
	fmt.Println("After:", result)

	//strings.ReplaceAll(result, "  ", " ")
	//fmt.Println(result)
	fmt.Println(strd)

	//(Ex: "I was sitting over there ,and then BAMM !!" ->
	// "I was sitting over there, and then BAMM!!").
}

/*
for strings.Contains(str, "  ") {
	str = strings.ReplaceAll(str, "  ", " ")
}

*/
