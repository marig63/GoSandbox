package kata

import (
	"fmt"
	"strings"
)

func RangeExtraction(list []int) string {

	var result []string
	listSize := len(list)
	i := 0

	for i < listSize {

		for j := listSize - 1; j >= i; j-- {

			valueLeft := list[i]
			valueRight := list[j]
			distance := j - i

			if valueLeft+distance == valueRight && distance > 1 {
				result = append(result, fmt.Sprintf("%d-%d", valueLeft, valueRight))
				i = j
			} else {
				if i == j {
					result = append(result, fmt.Sprintf("%d", valueLeft))
				}
			}
		}
		i++
	}

	return strings.Join(result, ",")
}
