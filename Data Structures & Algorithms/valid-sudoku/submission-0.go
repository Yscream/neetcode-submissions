func isValidSudoku(board [][]byte) bool {
	m := make(map[string]map[int]map[byte]byte)
	m["row"] = make(map[int]map[byte]byte)
	m["col"] = make(map[int]map[byte]byte)
	m["subBox"] = make(map[int]map[byte]byte)

	for i, row := range board {
		m["row"][i] = make(map[byte]byte)
		for j, el := range row {
			// j is col
			if m["col"][j] == nil {
				m["col"][j] = make(map[byte]byte)
			}
			if el == '.' {
				continue
			}
			m["row"][i][el]++
			if m["row"][i][el] > 1 {
				return false
			}
			m["col"][j][el]++
			if m["col"][j][el] > 1 {
				return false
			}
			
			x := i / 3
			y := j / 3
			key := x*10+y
			if m["subBox"][key] == nil {
				m["subBox"][key] = make(map[byte]byte)
			}
			m["subBox"][key][el]++
			if m["subBox"][key][el] > 1 {
				return false 
			}
		}
	}
	
	return true
}
