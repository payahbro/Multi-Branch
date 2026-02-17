package main

import (
	"fmt"
	"testing"
	"unicode"
)

func isPalindrome(s string) bool {
	left, right := 0, len(s)-1

	for left < right {
		// skip non-alphanumeric
		for left < right && !unicode.IsLetter(rune(s[left])) && !unicode.IsDigit(rune(s[left])) {
			left++
		}

		for left < right && !unicode.IsLetter(rune(s[right])) && !unicode.IsDigit(rune(s[right])) {
			right--
		}

		if unicode.ToLower(rune(s[left])) != unicode.ToLower(rune(s[right])) {
			// write your code here
			return false
		}

		// if character in left or right pointer is the same, then...
		left++
		right--
	}

	return true
}

func TestEducative(t *testing.T) {
	fmt.Println(isPalindrome("p"))
}
