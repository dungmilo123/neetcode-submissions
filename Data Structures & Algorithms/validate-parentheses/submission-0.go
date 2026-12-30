func isValid(s string) bool {
	if len(s) % 2 != 0 {
		return false
	}
    match := map[byte]byte {')': '(', ']': '[', '}': '{'}
	a := []byte{}
	for i := range s {
		if opening, ok := match[s[i]]; ok{
			if len(a) == 0 || a[len(a)-1] != opening {
				return false
			}
			a = a[:len(a)-1]
		}else {
			a = append(a, s[i])
		}
}
return len(a) == 0
}
