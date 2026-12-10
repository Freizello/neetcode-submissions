var a rune = 'a'
func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	var cl [26]int
	for _, sc := range s {
		cl[sc-a]++
	}

	for _, tc := range t { 
		if cl[tc-a] <= 0 {
			return false
		}

		cl[tc-a]--
	}

	for _, v := range cl {
		if v < 0 || v > 0 {
			return false
		}
	}
	return true
}
