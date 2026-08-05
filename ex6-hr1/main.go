package main

import (
	"fmt"
	"strings"
)

func camelcase(s string) int32 {
	var cnt int32 = 0
	for _, c := range s {
		if 'A' <= c && c <= 'Z' {
			cnt += 1
		}
	}
	if cnt != 0 || len(s) != 0 {
		return cnt + 1
	}
	return cnt
}

func caesarCipher(s string, k int32) string {
	k %= 26
	var builder strings.Builder
	for _, c := range s {
		d := c + k
		if 'a' <= c && c <= 'z' {
			if 'a' > d || d > 'z' {
				d = c - (26 - k)
			}
		} else if 'A' <= c && c <= 'Z' {
			if 'A' > d || d > 'Z' {
				d = c - (26 - k)
			}
		} else {
			d = c
		}
		builder.WriteString(string(d))
	}
	return builder.String()
}

func main() {
	s := "helloWorld"
	k := 3
	fmt.Println("Test 1: camelcase")
	fmt.Println(camelcase(s))
	fmt.Println("Test 2: caesarCipher")
	fmt.Println(caesarCipher(s, int32(k)))
}
