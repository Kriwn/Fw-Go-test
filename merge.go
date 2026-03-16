package merge

import (
	"math"
)

func Merge(collection1, collection2, collection3 []int) []int {
	i := 0;
	j := len(collection2) - 1; // descending order
	k := 0

	result := make([]int, 0, len(collection1) + len(collection2) + len(collection3))

	for i < len(collection1) || j >= 0 || k < len(collection3) {
		val1 := math.MaxInt
		val2 := math.MaxInt
		val3 := math.MaxInt
		if i < len(collection1) {
			val1 = collection1[i]
		}
		if j >= 0 {
			val2 = collection2[j]
		}
		if k < len(collection3) {
			val3 = collection3[k]
		}
		min := val1
		flag := 1
		if val2 < min {
			min = val2
			flag = 2
		}
		if val3 < min {
			min = val3
			flag = 3
		}
		if val2 < min {
			min = val2
		}
		if val3 < min {
			min = val3
		}
		result = append(result, min)
		switch flag {
		case 1:
			i++
		case 2:
			j--
		case 3:
			k++
		}
	}
	return result
}
