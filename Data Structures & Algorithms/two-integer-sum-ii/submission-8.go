func twoSum(numbers []int, target int) []int {
	m := make(map[int]int)

	for i, n := range numbers {
		m[n] = i
	}

	for i, n := range numbers {
		x := -n-(-target)
		j, ok := m[x]
		if ok {
			return []int{i+1, j+1}
		}
	}

	return []int{}
}
