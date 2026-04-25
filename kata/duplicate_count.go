package kata

import "strings"

func DuplicateCount(s1 string) int {

	var letterCount = make(map[string]int)

	for _, c := range s1 {
		letterCount[strings.ToLower(string(c))]++
	}

	result := 0
	for _, v := range letterCount {
		if v > 1 {
			result++
		}
	}

	return result
}
