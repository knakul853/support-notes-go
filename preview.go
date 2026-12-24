package main

// preview returns the first length characters of body.
func preview(body string, length int) string {
	if len(body) <= length {
		return body
	}
	return body[:length]
}
