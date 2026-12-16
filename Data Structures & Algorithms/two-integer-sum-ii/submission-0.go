func twoSum(numbers []int, target int) []int {
	result := make([]int, 2)
	l, r := 0, len(numbers) - 1
	for l < r {
		curr := numbers[l] + numbers[r]
		if curr == target{
			result[0] = l+1
			result[1] = r+1
			return result
		} else if curr < target {
			l++
		}else if curr > target {
			r--
		}
	}
	return result
}
