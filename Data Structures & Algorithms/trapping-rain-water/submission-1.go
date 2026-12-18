func trap(height []int) int {
	if len(height) <= 1{
		return 0
	}
	leftMax, rightMax := 0,0
	left, right := 0, len(height)-1
	result := 0
	for left < right{
		if height[left] <= height[right]{
			if leftMax < height[left]{
				leftMax = height[left]
			}
			result += max(0, leftMax - height[left])
			left++
		}else{
			if rightMax < height[right]{
				rightMax = height[right]
			}
			result += max(0, rightMax - height[right])
			right--
		}
	}
	return result
}
