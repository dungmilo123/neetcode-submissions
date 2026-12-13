func groupAnagrams(strs []string) [][]string {
	groups := make(map[[26]int][]string) //hats: [h:1, a:1, t:1, s:1] map to "hats"

	for _, str := range strs{
		var count [26]int
		for i := 0; i < len(str); i++{
			count[str[i]-'a']++
		}
		groups[count] = append(groups[count], str)
	}
	result := make([][]string, 0, len(groups))
	for _, group := range groups{
		result = append(result, group)
	}
	return result
}


