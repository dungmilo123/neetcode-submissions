func hasDuplicate(nums []int) bool {
    seen := make(map[int]int)

	for _, num := range nums{
		_, exists := seen[num]
		if exists{
			return true
		}else {
			seen[num] = 0
		}
	}
	return false
}
