func twoSum(nums []int, target int) []int {
    numsIdx := make(map[int]int, len(nums))
	for i, v := range nums {
		comp := target - v

		if _, ok := numsIdx[comp]; ok {
			return []int{numsIdx[comp], i}
		} else {
			numsIdx[v] = i
		}
	}
	return nil
}
