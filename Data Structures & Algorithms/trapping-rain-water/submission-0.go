func trap(height []int) int {
	if len(height) <= 1{
		return 0
	}
	if len(height) == 2{
		return min(height[0], height[1])
	}

	leftMax := make([]int, len(height))
	rightMax := make([]int, len(height)) //leftMax, rightMax of a position
	leftMax[0] = 0
	rightMax[len(height)-1] = 0

	for i:= 1; i <= len(height) - 1; i++{
		leftMax[i] = max(leftMax[i-1], height[i-1])
	}
	for i:= len(height) - 2; i >= 0; i--{
		rightMax[i] = max(rightMax[i+1], height[i+1])
	}

	result := 0
	for i := range height{
		result += max(0, min(leftMax[i], rightMax[i]) - height[i])
	}
	return result
}
