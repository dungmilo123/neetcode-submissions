func checkInclusion(s1 string, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}
	var count1, count2 [26]int
	for i := 0; i < len(s1); i++ {
		count1[s1[i]-'a']++
		count2[s2[i]-'a']++
	}
	if count1 == count2 {
		return true
	}
	for right := len(s1); right < len(s2); right++ {
		count2[s2[right]-'a']++
		count2[s2[right-len(s1)]-'a']--
		if count1 == count2 {
			return true
		}
	}
	return false
}