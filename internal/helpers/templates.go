package helpers

// Iterate returns a slice of ints starting at 0 going to count-1
func Iterate(count int) []int {
	var items []int
	for i := range count {
		items = append(items, i)
	}
	return items
}

func Add(a, b int) int {
	return a + b
}
