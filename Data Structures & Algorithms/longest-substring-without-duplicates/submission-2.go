func lengthOfLongestSubstring(s string) int {
	if len(s) == 0{
		return 0
	}
	if len(s) == 1{
		return 1
	}
	existed := make(map[byte]int, 26)
	left:= 0
	result := 0
	for right := 0; right < len(s); right++{
		if prev, ok := existed[s[right]]; ok && prev >= left{
			left = prev + 1
		}
		existed[s[right]] = right
		result = max(result, right - left + 1)
	}
	return result
}
