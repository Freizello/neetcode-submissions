func topKFrequent(nums []int, k int) []int {
	var numFreq = make(map[int]int)
	var freqNumList = make([][]int, len(nums)+1)

	for _, value := range nums {
		numFreq[value]++
	}

	for num, freq := range numFreq {
		freqNumList[freq] = append(freqNumList[freq], num)
	}
	res := make([]int, 0, k)
	for i := len(nums); i >= 0; i-- {
		for _, num := range freqNumList[i] {
		res = append(res, num)
		if len(res) == k {
			return res
		}}
	}
	return res
}
