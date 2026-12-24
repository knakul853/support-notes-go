package main

import "unicode"

const zeroWidthJoiner = '\u200d'

// preview returns the first length characters of body, keeping accents and joined emoji whole.
func preview(body string, length int) string {
	count, joined := 0, false
	for i, r := range body {
		if joined || r == zeroWidthJoiner || unicode.Is(unicode.M, r) {
			joined = r == zeroWidthJoiner
			continue
		}
		if count == length {
			return body[:i]
		}
		count++
	}
	return body
}
