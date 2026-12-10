func twoSum(nums []int, target int) []int {
	var out = make([]int,0)
    numsIdx := make(map[int]int, len(nums))
	for i, v := range nums {
		comp := target - v

		if _, ok := numsIdx[comp]; ok {
			out = []int{numsIdx[comp], i}
		} else {
			numsIdx[v] = i
		}
	}
	return out
}
