package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	content1, _ := os.ReadFile(os.Args[1])
	content := string(content1)
	words := strings.Split(string(content), " ")

	// s1 := reloaded1((words))
	// s2 := reloaded2(s1)
	s3 := movePunctuation(words)

	fmt.Println(s3)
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

func isPunctuation1(r byte) bool {
	punctuations := ".,!?:;"
	for i := 0; i < len(punctuations); i++ {
		if r == punctuations[i] {
			return true
		}
	}
	return false
}

func movepunctuation(words []string) []string {
	if len(words) == 0 {
		return words
	}

	for i := 0; i < len(words); i++ {
		runes := []rune(words[i])
		j := 0

		// Identify leading punctuations in a word
		for ; j < len(runes) && isPunctuation1(runes[j]); j++ {
		}

		// If leading punctuations exist, move them to the end of the previous word
		if j > 0 && i > 0 {
			words[i] = string(runes[j:])
			words[i-1] += string(runes[:j])
		}
	}

	return words
}

/*
	func movepunctuation(word []string) []string {
		b := 0
		for i := 0; i < len(word); i++ {
			for j := 0; j < len(word[i]); j++ {
				if isPunctuation1(word[i][j]) {
					if i-1 >= 0 {

						b++

						word[i-1] = word[i-1] + string(word[i][j])
					}
				} else {
					break
				}
			}
			if b < len(word[i]) {
				word = word[1:]
			}
		}

		return word
	}
*/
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
	return t
}
