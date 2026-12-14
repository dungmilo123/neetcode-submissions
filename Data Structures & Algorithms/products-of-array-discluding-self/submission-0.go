func productExceptSelf(nums []int) []int {
	result := make([]int, len(nums))
	leftProd, rightProd := 1,1
	for i := 0; i < len(nums); i++{
		result[i] = leftProd
		leftProd *= nums[i]
	}
	for i := len(nums) - 1; i >= 0; i--{
		result[i] *= rightProd
		rightProd *= nums[i]
	}
	return result
}
