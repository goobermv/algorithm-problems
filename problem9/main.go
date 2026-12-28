package main

import "fmt"

func isPalindrome(s string) bool {
	l := len(s) - 1

	for i := 0; i <= (l - i); i++ {
		if s[i] == s[l-i] {
			continue
		} else {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isPalindrome("level"))
	fmt.Println(isPalindrome("radar"))
	fmt.Println(isPalindrome("hello"))
	fmt.Println(isPalindrome("abba"))
	fmt.Println(isPalindrome("golang"))
	fmt.Println(isPalindrome(""))
}
