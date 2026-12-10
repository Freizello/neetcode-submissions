func isPalindrome(s string) bool {
	// stripped the s
	// stripped symbols (?, !, etc)
	reg := regexp.MustCompile(`[^a-zA-Z0-9 ]+`)
	s = reg.ReplaceAllString(s, "")

	sp := strings.Join(strings.Split(s, " "), "")

	p1 := 0
	p2 := len(sp) - 1
	for _, _ = range sp {
		s1 := strings.ToLower(string(sp[p1]))
		s2 := strings.ToLower(string(sp[p2]))
		if s1 != s2 {
			return false
		}
		p1++
		p2--
	}
	return true
}
