func productExceptSelf(nums []int) []int {
	prefixes, suffixes := make([]int, len(nums)), make([]int, len(nums)) // map punya overhead memory yang ga perlu
	prefixes[0] = 1
	for i:=0;i<len(nums);i++{
		if i == 0 {
			continue
		}
		prefixes[i] = prefixes[i-1] * nums[i-1]
	}

	for i:=len(nums)-1;i>=0;i--{
		if i == len(nums)-1 {
			suffixes[len(nums)-1]=1
			continue
		}
		suffixes[i] = suffixes[i+1] * nums[i+1]

	} 
	out := make([]int, len(nums))
	for i, _ := range nums {
		out[i] = prefixes[i] * suffixes[i]
	}

	return out
}
