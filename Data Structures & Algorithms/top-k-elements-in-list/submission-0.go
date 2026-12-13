import (
	"slices"
	"maps"
	"cmp"
)

func topKFrequent(nums []int, k int) []int {
	count := make(map[int]int)
	for _, num := range nums{
		count[num]++
	}
	keys := slices.Collect(maps.Keys(count))
	slices.SortFunc(keys, func (a, b int) int{
		return cmp.Compare(count[b],count[a])
	})
	return keys[:k]
}
