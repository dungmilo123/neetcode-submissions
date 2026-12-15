func isPalindrome(s string) bool {
	processedString := processString(s)
	l, r := 0, len(processedString) - 1
	for l <= r{
		if processedString[l] != processedString[r] {
			return false
		}
		if l == r{
			return true
		}
		l++
		r--
	}
	return true
}

func processString(s string) string{
	processedString := ""
	var b strings.Builder
	for _, char := range s{
		if !isAlnum(byte(char)){
			continue
		}
		b.WriteByte(toLower(byte(char)))
	}
	processedString = b.String()
	return processedString
}

func isAlnum(b byte) bool{
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func toLower(b byte) byte{
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}