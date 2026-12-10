func hasDuplicate(nums []int) bool {
    var dupMap = map[int]struct{}{}


	for _,  i:= range nums {
		_, ok := dupMap[i]
		if ok {
			return true
		}
		dupMap[i] = struct{}{}
	}
	return false
	
	

}
