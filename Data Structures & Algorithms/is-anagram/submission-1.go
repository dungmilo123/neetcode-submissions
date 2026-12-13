func isAnagram(s string, t string) bool {
	charCount := make(map[string]int)

	for _, char := range s{
		char := string(char)
		_, exists := charCount[char]
		if !exists {
			charCount[char] = 1
		}else {
			charCount[char]++
		}
	}
	for _, char := range t{
		char := string(char)
		_, exists := charCount[char]
		if !exists{
			return false
		}else {
			charCount[char]--
			if charCount[char] == 0{
				delete(charCount, char)
			}
		}
	}
	if len(charCount) == 0{
		return true
	} else {
		return false
	}
}
