package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func handleSingleQuote(text []string) []string {
	teext := strings.Join(text, " ")

	// handle single quote in don't
	dont := regexp.MustCompile(`([a-zA-Z]+)'([a-zA-Z]{1}\s)(\w*)`)
	teext = dont.ReplaceAllString(teext, "$1\\syked\\$2$3")

	re := regexp.MustCompile(`\s*'\s*(.*?)\s*'\s*`)
	teext = re.ReplaceAllString(teext, " '$1' ")

	afterdont := regexp.MustCompile(`\\syked\\`)
	teext = afterdont.ReplaceAllString(teext, "'")

	last := strings.Fields(string(teext))

	return last
}

func handlePunctuation(text []string) []string {
	teext := strings.Join(text, " ")

	re := regexp.MustCompile(`\s*([.,!?:;])`)
	teext = re.ReplaceAllString(teext, "$1")

	re = regexp.MustCompile(`\s*([.,!?:;]+)\s*`)
	teext = re.ReplaceAllString(teext, "$1 ")

	last := strings.Fields(string(teext))
	return last
}

func handlesticker(text []string) []string {
	teext := strings.Join(text, " ")

	sticker := regexp.MustCompile(`\)\(`)
	teext = sticker.ReplaceAllString(teext, ") (")

	last := strings.Fields(string(teext))

	return last
}

func reloaded(t []string) []string {
	i := 0

	for i+1 <= len(t) && i >= 0 {
		if t[i] == "(cap," || t[i] == "(low," || t[i] == "(up," {
			if len(t)-1 >= i+1 {
				stringnum := CatchOnlyNumber(t[i+1])

				num, err := strconv.Atoi(stringnum)
				if err != nil {
					// Handle error appropriately, here we just skip to the next iteration
					i += 1
					continue
				}
				start := i - num
				if start < 0 {
					start = 0
				}

				switch t[i] {
				case "(cap,":
					for j := start; j < i; j++ {
						t[j] = strings.ToLower(t[j])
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
				i = i - 1
			}
		} else if t[i] == "(cap)" || t[i] == "(up)" || t[i] == "(low)" || t[i] == "(hex)" || t[i] == "(bin)" {
			if i > 0 {
				switch t[i] {
				case "(cap)":
					t[i-1] = strings.ToLower(t[i-1])

					t[i-1] = strings.Title(t[i-1])
				case "(up)":
					t[i-1] = strings.ToUpper(t[i-1])
				case "(low)":
					t[i-1] = strings.ToLower(t[i-1])
				case "(hex)":

					decimalInt, err := strconv.ParseInt(t[i-1], 16, 64)
					if err != nil {
						fmt.Println("input inccorect ")
						break
					}
					t[i-1] = strconv.Itoa(int(decimalInt))
				case "(bin)":

					decimal, err := strconv.ParseInt(t[i-1], 2, 64)
					if err != nil {
						fmt.Println("input inccorect ")
						break
					}

					t[i-1] = strconv.Itoa(int(decimal))
				}

				t = append(t[:i], t[i+1:]...)
			} else {
				// Remove the marker if it's the first element
				t = t[1:]
			}
		} else {
			i++
		}
	}
	return t
}

func vowels(v string) bool {
	if v == "a" || v == "e" || v == "i" || v == "o" || v == "u" || v == "h" {
		return true
	}
	return false
}

// appends "n" to words an
func addSuffixToVowels(words []string) []string {
	for i := 0; i < len(words)-1; i++ {
		if (words[i] == "A" || words[i] == "a") || (words[i][len(words[i])-1] == 'a' && isNotAlpha(words[i][len(words[i])-1])) {
			if vowels(strings.ToLower(string(words[i+1][0]))) {
				words[i] = words[i] + "n"
			}
		}
	}
	return words
}

func isNotAlpha(ch byte) bool {
	return !unicode.IsLetter(rune(ch))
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

func main() {
	if len(os.Args) != 3 {
		fmt.Println("error: more or less than 2 files")
		os.Exit(1)
	}

	content, _ := os.ReadFile(os.Args[1])
	contentr := (strings.Split(string(content), "\n"))
	var last []string
	for i := 0; i < len(contentr); i++ {
		str := strings.Fields(string(contentr[i]))
		// fmt.Println(str)
		//	str[i] = str[i]
		m0 := handlesticker(str)
		m1 := addSuffixToVowels(m0)
		m2 := reloaded(m1)

		m3 := handlePunctuation(m2)
		m4 := handleSingleQuote(m3)
		f := strings.Join(m4, " ")

		last = append(last, f)
		if i != len(contentr)-1 {
			last = append(last, "\n")
			continue
		}

	}
	lasts := strings.Join(last, "")

	err := os.WriteFile(os.Args[2], []byte(lasts), 0o644)
	if err != nil {
		panic(err)
	}
}
