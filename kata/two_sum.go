package kata

func TwoSum(nums []int, target int) []int {

	var candidates = map[int]int{}

	for num := 0; num < len(nums); num++ {
		complement := target - nums[num]

		if _, exists := candidates[complement]; exists {
			return []int{candidates[complement], num}
		} else {
			candidates[nums[num]] = num
		}
	}

	return nil
}
