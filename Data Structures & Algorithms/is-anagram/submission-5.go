
func isAnagram(s string, t string) bool {
	var sList = strings.Split(s, "")
	var tList = strings.Split(t, "")

	if len(sList) != len(tList) {
		return false
	}

	var checker = make(map[string]int)

	for _, s := range sList {
		checker[s]=checker[s]+1
	}

	for _, t := range tList {

		if _, ok := checker[t]; !ok {
			return false
		} 
		if checker[t] <= 0 {
			return false
		}

		checker[t]=checker[t]-1
	}

	var sum int
	for _, v := range checker {
		if v < 0 || v > 0 {
			return false
		}
	}

	fmt.Printf("%+v\n", checker)

	if sum == 0 {
		return true
	}
	return false
}
