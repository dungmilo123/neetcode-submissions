func minWindow(s string, t string) string {
    if len(t) == 0 || len(t) > len(s) {
        return ""
    }

    need := map[byte]int{}
    window := map[byte]int{}

    for i := range t {
        need[t[i]]++
    }

    minWindow := len(s) + 1
    start := 0
    left := 0
    formed := 0
    required := len(need)

    for right := range s {
        window[s[right]]++

        if window[s[right]] == need[s[right]] {
            formed++
        }

        for formed == required {
            if right - left + 1 < minWindow {
                minWindow = right - left + 1
                start = left
            }

            window[s[left]]--

            if window[s[left]] < need[s[left]] {
                formed--
            }

            left++
        }
    }

    if minWindow > len(s) {
        return ""
    }

    return s[start : start + minWindow]
}