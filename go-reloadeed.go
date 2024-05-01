package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func reloaded2(t []string) []string {
	i := 0
	for i+1 <= len(t)-1 {
		if t[i] == "(cap," || t[i] == "(low," || t[i] == "(up," {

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
		} else if t[i] == "(cap)" || t[i] == "(CAP)" || t[i] == "(up)" || t[i] == "(low)" || t[i] == "(hex)" || t[i] == "(bin)" {
			if i > 0 {
				switch t[i] {
				case "(cap)":
					t[i-1] = strings.Title(t[i-1])
				case "(up)":
					t[i-1] = strings.ToUpper(t[i-1])
				case "(low)":
					t[i-1] = strings.ToLower(t[i-1])
				case "(hex)":

					decimalInt, _ := strconv.ParseInt(t[i-1], 16, 64)
					t[i-1] = strconv.Itoa(int(decimalInt))
				case "(bin)":

					decimal, _ := strconv.ParseInt(t[i-1], 2, 64)
					t[i-1] = strconv.Itoa(int(decimal))

				}

				t = append(t[:i], t[i+1:]...)
			} else {
				// Remove the marker if it's the first element
				t = t[1:]
			}
		}

		i++

	}
	return t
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
	content, _ := os.ReadFile(os.Args[1])

	str := strings.Fields(string(content))

	fmt.Println(str)
	fmt.Println("\n")
	m1 := handleAN(str)
	m2 := reloaded2(m1)
	m3 := handlePunctuation(m2)
	m4 := handleSingleQuote(m3)
	last := strings.Join(m4, " ")
	fmt.Println(last)
}

func isPunctuation1(r rune) bool {
	punctuations := ".,!?:;"
	for _, p := range punctuations {
		if r == p {
			return true
		}
	}
	return false
}

/*
	func handleSingleQuote(text []string) []string {
		teext := strings.Join(text, " ")
		re := regexp.MustCompile(`\s+'\s*(.*)\s*?'\s*`)

		teext = re.ReplaceAllString(teext, "'$1'")

		last := strings.Fields(string(teext))
		return last
	}

	func handlePunctuation(text []string) []string {
		teext := strings.Join(text, " ")
		re := regexp.MustCompile(`\s*([.,!?:;])`)
		teext = re.ReplaceAllString(teext, "$1")
		re = regexp.MustCompile(`\s*([\.,!\?\:;]+)\s+`)
		teext = re.ReplaceAllString(teext, " $1")

		last := strings.Fields(string(teext))

		return last
	}
*/
func handleSingleQuote(text []string) []string {
	teext := strings.Join(text, " ")
	re := regexp.MustCompile(`\s*'\s*(.*?)\s*'\s*`)

	teext = re.ReplaceAllString(teext, " '$1' ")

	last := strings.Fields(string(teext))
	return last
}

func handlePunctuation(text []string) []string {
	teext := strings.Join(text, " ")
	re := regexp.MustCompile(`\s*([.,!?:;])`)
	teext = re.ReplaceAllString(teext, "$1")
	re = regexp.MustCompile(`\s*([\.,!\?\:;]+)\s*`)
	teext = re.ReplaceAllString(teext, "$1 ")

	last := strings.Fields(string(teext))

	return last
}

func handleAN(text []string) []string {
	teext := strings.Join(text, " ")
	changed := true

	re := regexp.MustCompile(`\b(a)\b\s+([aeiouAEIOU])`)

	for changed {

		newText := re.ReplaceAllString(teext, "an $2")
		// Check if any replacement was made
		if newText == teext {
			changed = false
		} else {
			teext = newText
		}
	}

	result := strings.Fields(teext)
	return result
}
