package clause

// SelectWithSeed is Table.Select with a chosen seed for shuffling tied rows,
// so a test can repeat a run or vary it.
func SelectWithSeed[Row any](table Table[Row], query Query[Row], tieSeed uint64) (*Selection[Row], error) {
	return table.selectWithSeed(query, tieSeed)
}
