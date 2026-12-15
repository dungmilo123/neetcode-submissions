func longestConsecutive(nums []int) int {
	numSet := make(map[int]bool, len(nums))
	for _, num := range nums{
		numSet[num] = true
	}
	longest := 0
	for num := range numSet{
		if _, exists := numSet[num - 1]; !exists{
			length := 1
			for numSet[num+length] {
				length++
			}
			if longest < length {
				longest = length
			}
		}
	}
	return longest
}
