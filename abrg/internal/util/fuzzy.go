package util

// EditDistance returns the edit distance the fuzzy search measures between a and b.
// Inserting or deleting an ASCII character costs 1 and any other character 3.
// A wrong kanji or kana therefore weighs three times as much as a wrong digit.
// MaxEditDistance is set on this scale.
// Substituting costs as much as the heavier of the two characters.
func EditDistance(a, b string) int {
	rb := []rune(b)
	// row[j] is the distance between the characters of a read so far and the first j of b.
	row := make([]int, len(rb)+1)
	for j, y := range rb {
		row[j+1] = row[j] + editCost(y)
	}
	for _, x := range a {
		cx := editCost(x)
		diag := row[0]
		row[0] += cx
		for j, y := range rb {
			above := row[j+1]
			if x == y {
				row[j+1] = diag
			} else {
				cy := editCost(y)
				row[j+1] = min(diag+max(cx, cy), above+cx, row[j]+cy)
			}
			diag = above
		}
	}
	return row[len(rb)]
}

// editCost returns what inserting or deleting r costs.
func editCost(r rune) int {
	if r < 0x80 {
		return 1
	}
	return 3
}
