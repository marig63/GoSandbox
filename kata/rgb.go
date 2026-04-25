package kata

import (
	"fmt"
)

func RGB(r, g, b int) string {

	red := int64(rangeCheck(r))
	green := int64(rangeCheck(g))
	blue := int64(rangeCheck(b))

	return fmt.Sprintf("%02X", red) +
		fmt.Sprintf("%02X", green) +
		fmt.Sprintf("%02X", blue)
}

func rangeCheck(value int) int {
	if value < 0 {
		return 0
	}
	if value > 255 {
		return 255
	}
	return value
}
