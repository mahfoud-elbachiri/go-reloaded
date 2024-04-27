package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	content, _ := os.ReadFile(os.Args[1])

	words := strings.Split(string(content), " ")

	for i, word := range words {
		if word == "(cap," || word == "(low," || word == "(up," {

			stringnum := CatchOnlyNumber(string(word[i+1]))

			num, err := strconv.Atoi(stringnum)
			if err != nil {
				// Handle error appropriately, here we just skip to the next iteration
				i += 2
				continue
			}
			start := i - num
			if start < 0 {
				start = 0
			}
			switch word {
			case "(cap,":
				for j := start; j < i; j++ {
					t[j] = strings.Title(t[j])
				}
			case "(low,":
				for j := start; j < i; j++ {
					t[j] = strings.ToLower(t[j])
				}
			case "(up,":
				for j := start; j < i; j++ {
					t[j] = strings.ToUpper(t[j])
				}
			}
			t = append(t[:i], t[i+2:]...)
			// Adjust the current index since we removed two elements
			i = i - 2
		}
	}
	fmt.Println(words)
	fmt.Println("\n")

	// m1 := reloaded1(str)
	// m2 := reloaded2(m1)

	fmt.Println("r2 : ", reloaded2(words))

	/*
		for i := 0; i < len(str); i++ {

			if ispunctuations(str[i]) {

				for _, w := range str[i] {

					if ispunctuations(string(w)) {
						if i-1 >= 0 {

							str[i-1] = str[i-1] + string(w)
							temp := str[i]
							//fmt.Println(temp)
							temp = temp[1:]
							str[i] = temp
						}
					}
				}
			}
		}
	*/

	// Convert the string to a slice of runes to handle potential Unicode characters and to be mutable.
	combinedString := strings.Join(words, " ")
	runes := []rune(combinedString)

	// Iterate through the slice of runes
	for i := 0; i < len(runes); i++ {
		// Check if the current rune is a punctuation
		if isPunctuation(runes[i]) {
			// Move all punctuation marks to the previous position if it's not at the start
			if i > 0 && !isPunctuation(runes[i-1]) {
				runes[i-1], runes[i] = runes[i], runes[i-1]
				// Skip the next character to avoid double swapping
				i++
			}
		}
	}

	// Convert the runes back to a string and print
	fmt.Println(string(runes))
}

func reloaded2(t []string) []string {
	i := 0
	for i < len(t) {
		if t[i] == "(cap," || t[i] == "(low," || t[i] == "(up," {
			stringnum := CatchOnlyNumber(t[i+1])
			num, err := strconv.Atoi(stringnum)
			if err != nil {
				// Handle error appropriately, here we just skip to the next iteration
				i += 2
				continue
			}
			start := i - num
			if start < 0 {
				start = 0
			}
			switch t[i] {
			case "(cap,":
				for j := start; j < i; j++ {
					t[j] = strings.Title(t[j])
				}
			case "(low,":
				for j := start; j < i; j++ {
					t[j] = strings.ToLower(t[j])
				}
			case "(up,":
				for j := start; j < i; j++ {
					t[j] = strings.ToUpper(t[j])
				}
			}
			t = append(t[:i], t[i+2:]...)
			// Adjust the current index since we removed two elements
			i = i - 2
		} else {
			i++
		}
	}
	return reloaded1((t))
}

func CatchOnlyNumber(input string) string {
	var output string
	for i := 0; i < len(input)-1; i++ {
		if input[i] >= '0' && input[i] <= '9' {
			output = output + string(input[i])
		}
	}

	return output
}

func reloaded1(s []string) []string {
	i := 0
	for i < len(s) {
		if s[i] == "(cap)" || s[i] == "(up)" || s[i] == "(low)" || s[i] == "(hex)" || s[i] == "(bin)" {
			if i > 0 {
				switch s[i] {
				case "(cap)":
					s[i-1] = strings.Title(s[i-1])
				case "(up)":
					s[i-1] = strings.ToUpper(s[i-1])
				case "(low)":
					s[i-1] = strings.ToLower(s[i-1])
				case "(hex)":

					decimalInt, _ := strconv.ParseInt(s[i-1], 16, 64)
					s[i-1] = strconv.Itoa(int(decimalInt))
				case "(bin)":

					decimal, _ := strconv.ParseInt(s[i-1], 2, 64)
					s[i-1] = strconv.Itoa(int(decimal))

				}

				s = append(s[:i], s[i+1:]...)
			} else {
				// Remove the marker if it's the first element
				s = s[1:]
			}
		} else {
			// Increment only if no removal happened
			i++
		}
	}
	return s // Join the elements into a single string
}

func ispunctuationds(s string) bool {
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
