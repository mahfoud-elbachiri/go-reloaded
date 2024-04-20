package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Deletechar(s string) string {
	var k string
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			k += string(s[i])
		}

	}
	return k
}

func reload() {

	var cc []string

	fileA := os.Args[1]

	file, err := os.ReadFile(fileA)
	if err != nil {
		fmt.Println("error")
	}

	cc = strings.Fields(string(file))

	for i := 0; i < len(cc); i++ {
		if cc[i] == "(hex)" {

			mod, _ := (strconv.ParseInt((cc[i-1]), 16, 64))

			cc[i-1] = strconv.Itoa(int(mod))
			cc = append(cc[:i], cc[i+1:]...)

		}
		if cc[i] == "(bin)" {

			mod, _ := (strconv.ParseInt((cc[i-1]), 2, 64))

			cc[i-1] = strconv.Itoa(int(mod))

			cc = append(cc[:i], cc[i+1:]...)

		}

		if cc[i] == "(up)" {

			cc[i-1] = strings.ToUpper(cc[i-1])
			cc = append(cc[:i], cc[i+1:]...)

		}

		if cc[i] == "(low)" {

			cc[i-1] = strings.ToLower(cc[i-1])
			cc = append(cc[:i], cc[i+1:]...)

		}

		if cc[i] == "(cap)" {

			cc = append(cc[:i], cc[i+1:]...)

		}

		if cc[i] == "(hex," {

			var param int
			b := Deletechar(cc[i+1])
			param, err = strconv.Atoi(b)
			if err != nil {
				print("Error")
			}
			for j := i - param; j < i; j++ {
				mod, err := (strconv.ParseInt(string(cc[j]), 16, 32))
				if err != nil {
					fmt.Println(err)
				}
				cc[j] = strconv.Itoa(int(mod))

			}
			cc = append(cc[:i], cc[i+2:]...)
		}

	}

	fmt.Println(cc)
	fmt.Println(cc)
}

func maisn() {

	reload()
}
