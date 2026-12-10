func topKFrequent(nums []int, k int) []int {
	var numFreq = make(map[int]int)
	for _, value := range nums {
		numFreq[value]++
	}
	
	maxFreq := 0
	for _, freq := range numFreq {
		if freq > maxFreq {
			maxFreq = freq
		}
	}

	var freqNumList = make([][]int, maxFreq+1)
	for num, freq := range numFreq {
    freqNumList[freq] = append(freqNumList[freq], num)
}


	res := make([]int, 0, k)
	for i := maxFreq; i >= 0; i-- {
		for _, num := range freqNumList[i] {
		res = append(res, num)
		if len(res) == k {
			return res
		}}
	}
	return res
}
