package sliding_window_maximum

func MaxSlidingWindow(nums []int, k int) []int {
	var maxList []int

	var slice = initSlice(nums, k)
	maxList = append(maxList, nums[slice[0]])

	for i := k; i < len(nums); i++ {

		if slice[0] <= (i - k) {
			slice = slice[1:]
		}

		slice = processNextElement(slice, nums, nums[i], i)

		maxList = append(maxList, nums[slice[0]])
	}

	return maxList
}

func initSlice(nums []int, k int) []int {
	slice := make([]int, 1)

	slice[0] = 0

	for i := 1; i < k; i++ {
		slice = processNextElement(slice, nums, nums[i], i)
	}

	return slice
}

func processNextElement(slice []int, nums []int, element int, index int) []int {

	if len(slice) == 0 {
		slice = append(slice, index)
		return slice
	}

	i := len(slice) - 1 // reverse loop help to improve time complexity
	for i >= 0 && element > nums[slice[i]] {
		slice = slice[:len(slice)-1]
		i--
	}

	slice = append(slice, index)

	return slice
}
