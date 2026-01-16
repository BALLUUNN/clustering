package stats

import (
	"sort"
)

// SquaredEuclideanDistance вычисляет квадрат евклидового расстояния
func SquaredEuclideanDistance(p1, p2 []float64) float64 {
	var sum float64
	for i := 0; i < len(p1); i++ {
		diff := p1[i] - p2[i]
		sum += diff * diff
	}
	return sum // Корень не извлекаем, так как просили квадрат
}

// CalcMean вычисляет среднее значение
func CalcMean(data []int) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0
	for _, v := range data {
		sum += v
	}
	return float64(sum) / float64(len(data))
}

// CalcMedian вычисляет медиану
func CalcMedian(data []int) float64 {
	if len(data) == 0 {
		return 0
	}
	// Копируем и сортируем, чтобы не менять исходный массив
	sorted := make([]int, len(data))
	copy(sorted, data)
	sort.Ints(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		return float64(sorted[mid-1]+sorted[mid]) / 2.0
	}
	return float64(sorted[mid])
}

// CalcMode вычисляет моду (наиболее частое значение)
func CalcMode(data []int) int {
	if len(data) == 0 {
		return 0
	}
	counts := make(map[int]int)
	maxCount := 0
	mode := data[0]

	for _, v := range data {
		counts[v]++
		if counts[v] > maxCount {
			maxCount = counts[v]
			mode = v
		}
	}
	return mode
}
