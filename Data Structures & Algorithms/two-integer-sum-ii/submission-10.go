func twoSum(numbers []int, target int) []int {
	m := make(map[int]int)

	for i, n := range numbers {
		x := target - n
		if j, ok := m[x]; ok {
			return []int{j + 1, i + 1} 
		}

		m[n] = i
	}
	
	return []int{}
}
