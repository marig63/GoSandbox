package kata

import "strings"

const separator = " "

func SpinWords(str string) string {

	var result []string

	split := strings.Split(str, separator)

	for _, word := range split {
		if len(word) >= 5 {
			result = append(result, reverseString(word))
		} else {
			result = append(result, word)
		}
	}

	return strings.Join(result, separator)
}

func reverseString(str string) string {
	var result = ""
	for _, c := range str {
		result = string(c) + result

	}
	return result
}
