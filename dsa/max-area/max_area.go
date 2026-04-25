package max_area

func MaxArea(height []int) int {
	return maxArea(height)
}

func maxArea(height []int) int {

	// var maxAreaFound = 0

	// Brute Force: check every possible area of all subarrays of height

	// for all possible subarrays
	//   size = 9, one possibility: {1, 8, 6, 2, 5, 4, 8, 3, 7}
	//   size = 8, two possibility: {1, 8, 6, 2, 5, 4, 8, 3}
	//   size = 8, two possibility: {8, 6, 2, 5, 4, 8, 3, 7}
	//	...

	/*maxAreaFound := 0

	for i := len(height) - 1; i >= 1; i-- {

		for j := 0; j+i < len(height); j++ {
			area := min(height[j], height[i+j]) * i
			if (area) >= maxAreaFound {
				maxAreaFound = area
			}
		}

	}*/

	// Two Pointers approach:
	maxAreaFound := 0

	// initialize pointers

	leftPointer := 0
	rightPointer := len(height) - 1

	for leftPointer != rightPointer {

		area := min(height[leftPointer], height[rightPointer]) * (rightPointer - leftPointer)

		if area > maxAreaFound {
			maxAreaFound = area
		}

		if height[leftPointer] > height[rightPointer] {
			rightPointer--
		} else {
			leftPointer++
		}
	}

	return maxAreaFound
}
