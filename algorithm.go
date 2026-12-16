package main

import (
	"strings"
	"unicode"
)

// normalize mengubah teks menjadi huruf kecil dan memisahkan setiap kata
// dengan dua spasi, sehingga pencocokan hanya mengenai kata utuh.
func normalize(s string) string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) == 0 {
		return ""
	}
	return " " + strings.Join(words, "  ") + " "
}

// countIterative: T(n) = O(n·L), ruang tambahan O(1).
func countIterative(titles []string, term string) int {
	total := 0
	for i := 0; i < len(titles); i++ {
		total += strings.Count(titles[i], term)
	}
	return total
}

// countRecursive: T(n) = T(n-1) + O(L) = O(n·L), ruang stack O(n).
func countRecursive(titles []string, term string, n int) int {
	if n == 0 {
		return 0
	}
	return strings.Count(titles[n-1], term) + countRecursive(titles, term, n-1)
}
