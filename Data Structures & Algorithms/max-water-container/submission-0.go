func maxArea(heights []int) int {
	result := 0
	j,k := 0, len(heights) - 1
	for j < k {
		currValue := (k-j) * min(heights[j], heights[k])
		if currValue > result {
			result = currValue
		}
		if heights[j] < heights[k]{
			j++
		}else if heights[j] > heights[k]{
			k--
		}else{
			j++
			k--
		}
	}
	return result
}
