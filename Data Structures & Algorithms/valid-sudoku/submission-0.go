func isValidSudoku(board [][]byte) bool {
	var row, col, box [9][9]bool
	for r, currRow := range board{
		for c, cell := range currRow{
			if cell == '.' {
				continue
			}
			num := cell - '1'
			boxIndex := ( r/ 3) * 3 + (c / 3)
			if row[r][num] || col[c][num] || box[boxIndex][num]{
				return false
			} else {
				row[r][num] = true
				col[c][num] = true
				box[boxIndex][num] = true
			}
		}
	}
	return true
}
