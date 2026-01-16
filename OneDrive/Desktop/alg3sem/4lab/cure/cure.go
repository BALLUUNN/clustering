package cure

import (
	"dataset/4lab/stats"
	"math"
	"math/rand"
	"sort"
	"time"
)

// Point представляет точку данных
type Point struct {
	ID       int
	Features []float64
	Cluster  int
}

// Cluster структура для иерархического этапа
type Cluster struct {
	ID              int
	Points          []*Point
	Representatives [][]float64
	Centroid        []float64
}

// CureConfig хранит настройки
type CureConfig struct {
	K          int
	NumRep     int
	Alpha      float64
	SampleSize int
}

// RunCURE запускает алгоритм CURE с исправлениями
func RunCURE(data [][]float64, config CureConfig) []int {
	if len(data) == 0 {
		return []int{}
	}

	rand.Seed(time.Now().UnixNano())

	// 1. Подготовка данных
	allPoints := make([]*Point, len(data))
	for i, features := range data {
		allPoints[i] = &Point{ID: i, Features: features, Cluster: -1}
	}

	// 2. Нормализация данных для лучшей кластеризации
	normalizedData := normalizeData(data)
	for i := range allPoints {
		allPoints[i].Features = normalizedData[i]
	}

	// 3. Случайная выборка
	sampleSize := config.SampleSize
	if sampleSize > len(data) {
		sampleSize = len(data)
	}

	// Случайная перестановка индексов для выборки
	indices := make([]int, len(allPoints))
	for i := range indices {
		indices[i] = i
	}
	rand.Shuffle(len(indices), func(i, j int) {
		indices[i], indices[j] = indices[j], indices[i]
	})

	samplePoints := make([]*Point, sampleSize)
	for i := 0; i < sampleSize; i++ {
		samplePoints[i] = allPoints[indices[i]]
	}

	// 4. Инициализация кластеров
	clusters := make([]*Cluster, len(samplePoints))
	for i, p := range samplePoints {
		clusters[i] = &Cluster{
			ID:     i,
			Points: []*Point{p},
		}
	}

	// 5. Иерархическая кластеризация
	for len(clusters) > config.K {
		if len(clusters) <= 1 {
			break
		}

		minDist := math.MaxFloat64
		mergeI, mergeJ := -1, -1

		// Поиск ближайших кластеров
		for i := 0; i < len(clusters); i++ {
			for j := i + 1; j < len(clusters); j++ {
				dist := completeLinkageDistance(clusters[i], clusters[j])
				if dist < minDist {
					minDist = dist
					mergeI, mergeJ = i, j
				}
			}
		}

		if mergeI == -1 || mergeJ == -1 {
			break
		}

		// Слияние кластеров
		clusters[mergeI].Points = append(clusters[mergeI].Points, clusters[mergeJ].Points...)
		clusters = append(clusters[:mergeJ], clusters[mergeJ+1:]...)
	}

	// 6. Генерация представителей
	for _, c := range clusters {
		generateRepresentatives(c, config.NumRep, config.Alpha)
	}

	// 7. Назначение всех точек к кластерам
	labels := assignPointsToClusters(allPoints, clusters)

	return labels
}

// completeLinkageDistance - расстояние Complete Linkage между кластерами
func completeLinkageDistance(c1, c2 *Cluster) float64 {
	maxDist := -1.0
	for _, p1 := range c1.Points {
		for _, p2 := range c2.Points {
			dist := stats.SquaredEuclideanDistance(p1.Features, p2.Features)
			if dist > maxDist {
				maxDist = dist
			}
		}
	}
	return maxDist
}

// normalizeData нормализует данные для лучшей кластеризации
func normalizeData(data [][]float64) [][]float64 {
	if len(data) == 0 {
		return data
	}

	normalized := make([][]float64, len(data))
	dim := len(data[0])

	// Вычисляем min и max для каждого признака
	mins := make([]float64, dim)
	maxs := make([]float64, dim)
	for i := range mins {
		mins[i] = math.MaxFloat64
		maxs[i] = -math.MaxFloat64
	}

	for _, point := range data {
		for i, val := range point {
			if val < mins[i] {
				mins[i] = val
			}
			if val > maxs[i] {
				maxs[i] = val
			}
		}
	}

	// Нормализуем
	for i, point := range data {
		normalized[i] = make([]float64, dim)
		for j, val := range point {
			if maxs[j] != mins[j] {
				normalized[i][j] = (val - mins[j]) / (maxs[j] - mins[j])
			} else {
				normalized[i][j] = 0.5
			}
		}
	}

	return normalized
}

// assignPointsToClusters назначает точки к ближайшим кластерам
func assignPointsToClusters(points []*Point, clusters []*Cluster) []int {
	labels := make([]int, len(points))

	for i, p := range points {
		bestCluster := -1
		minDist := math.MaxFloat64

		for clusterIdx, c := range clusters {
			// Используем минимальное расстояние до представителей
			for _, rep := range c.Representatives {
				dist := stats.SquaredEuclideanDistance(p.Features, rep)
				if dist < minDist {
					minDist = dist
					bestCluster = clusterIdx
				}
			}
		}

		if bestCluster == -1 {
			bestCluster = 0
		}
		labels[i] = bestCluster
	}

	return labels
}

// generateRepresentatives создает представителей кластера
func generateRepresentatives(c *Cluster, numRep int, alpha float64) {
	if len(c.Points) == 0 {
		c.Representatives = make([][]float64, 0)
		return
	}

	dim := len(c.Points[0].Features)

	// Вычисляем центроид
	centroid := make([]float64, dim)
	for _, p := range c.Points {
		for d := 0; d < dim; d++ {
			centroid[d] += p.Features[d]
		}
	}
	for d := 0; d < dim; d++ {
		centroid[d] /= float64(len(c.Points))
	}
	c.Centroid = centroid

	// Выбираем представителей - самые удаленные точки от центроида
	type pointDist struct {
		index int
		dist  float64
	}

	distances := make([]pointDist, len(c.Points))
	for i, p := range c.Points {
		distances[i] = pointDist{
			index: i,
			dist:  stats.SquaredEuclideanDistance(p.Features, centroid),
		}
	}

	// Сортируем по убыванию расстояния
	sort.Slice(distances, func(i, j int) bool {
		return distances[i].dist > distances[j].dist
	})

	// Берем top-N представителей
	numRep = min(numRep, len(c.Points))
	reps := make([][]float64, numRep)
	for i := 0; i < numRep; i++ {
		reps[i] = make([]float64, dim)
		copy(reps[i], c.Points[distances[i].index].Features)
	}

	// Стягивание представителей к центроиду
	c.Representatives = make([][]float64, numRep)
	for i, rep := range reps {
		shrunk := make([]float64, dim)
		for d := 0; d < dim; d++ {
			shrunk[d] = rep[d] + alpha*(centroid[d]-rep[d])
		}
		c.Representatives[i] = shrunk
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
