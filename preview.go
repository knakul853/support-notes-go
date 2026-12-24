package main

// preview returns the first length characters of body.
func preview(body string, length int) string {
	runes := []rune(body)
	if len(runes) <= length {
		return body
	}
	return string(runes[:length])
}
