
func groupAnagrams(strs []string) [][]string {
	var a rune = 'a'
	var chckMap = make(map[[26]int][]string)
	for _, value := range strs {
		var chck [26]int 
		for _, v := range value {
			chck[v-a]++
		}
		if chckMap[chck] == nil {
			chckMap[chck] = []string{value}
		} else{
			chckMap[chck] = append(chckMap[chck], value)
		}
	}

	fmt.Sprintf("%+v\n", chckMap)
	var out = make([][]string, len(chckMap))
	i := 0
	for _, v := range chckMap {
		out[i] = v
		i++	
	}
	return out
}
