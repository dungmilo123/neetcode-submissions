import "slices"
func threeSum(nums []int) [][]int {
	var result [][]int
	slices.Sort(nums)
	for i, num := range nums{
		if i > 0 && nums[i] == nums[i-1]{
			continue
		}
		target := -num // nums[i] + nums[j] + nums[k] = 0 -> -nums[i] = nums[j] + nums[k]
		j, k := i+1, len(nums) - 1
		for j < k{
			sum := nums[j] + nums[k]
			if sum == target{
				result = append(result, []int{nums[i], nums[j], nums[k]})
				for j < k && nums[j] == nums[j+1]{
					j++
				}
				for j < k && nums[k] == nums[k-1]{
					k--
				}
				j++
				k--
			}else if sum < target {
				j++
			}else {
				k--
			}
		}
	}
	return result
}
