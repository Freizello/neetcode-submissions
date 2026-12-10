
func isAnagram(s string, t string) bool {
	var checker = make(map[rune]int)
	for _, sChar := range s {
		checker[sChar]=checker[sChar]+1
	}

	for _, tChar := range t {
		if _, ok := checker[tChar]; !ok {
			return false
		} 
		if checker[tChar] <= 0 {
			return false
		}

		checker[tChar]=checker[tChar]-1
	}

	var sum int
	for _, v := range checker {
		if v < 0 || v > 0 {
			return false
		}
	}

	if sum == 0 {
		return true
	}
	return false
}
