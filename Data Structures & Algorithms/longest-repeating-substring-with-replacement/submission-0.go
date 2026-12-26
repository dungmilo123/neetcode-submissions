func characterReplacement(s string, k int) int {
	freq := make(map[byte]int)
	left := 0
	maxFreq := 0
	result := 0

	for right := 0; right < len(s); right++{
		freq[s[right]]++
		maxFreq = max(maxFreq, freq[s[right]])
		windowLen := right - left + 1
		if windowLen - maxFreq > k {
			freq[s[left]]--
			left++
		}
		result = max(result, right - left + 1)
	}
	return result
}
