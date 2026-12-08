func longestConsecutive(nums []int) int {
	longest := 0
	m := make(map[int]bool)

	for _, v := range nums {
		m[v]=true
	}

	for _, v := range nums {
		if !m[v-1] {
			length := 0
			for m[v+length] {
				length++
			}
			if length > longest {
				longest = length
			}
		}
	}
	return longest
}
