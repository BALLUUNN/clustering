package analysis

import (
	"dataset/4lab/cure"
	"fmt"
	"sort"
)

// CalculateRandIndex вычисляет индекс Rand между двумя разбиениями
func CalculateRandIndex(labelsA, labelsB []int) float64 {
	if len(labelsA) != len(labelsB) {
		fmt.Printf("Ошибка: Размеры массивов меток не совпадают (%d vs %d)\n", len(labelsA), len(labelsB))
		return 0
	}

	N := len(labelsA)
	limit := 1000
	if N > limit {
		N = limit
	}

	a, b, c, d := 0, 0, 0, 0

	for i := 0; i < N; i++ {
		for j := i + 1; j < N; j++ {
			sameInA := labelsA[i] == labelsA[j]
			sameInB := labelsB[i] == labelsB[j]

			if sameInA && sameInB {
				a++
			} else if !sameInA && !sameInB {
				b++
			} else if sameInA && !sameInB {
				c++
			} else {
				d++
			}
		}
	}

	totalPairs := a + b + c + d
	if totalPairs == 0 {
		return 0
	}

	return float64(a+b) / float64(totalPairs)
}

// FeatureInfo хранит информацию о важности признака
type FeatureInfo struct {
	Index       int
	Importance  float64
	Description string
}

// FeatureSelectionDelV2 - улучшенная версия отбора признаков
func FeatureSelectionDelV2(data [][]float64, baseLabels []int, cureCfg cure.CureConfig) []int {
	if len(data) == 0 || len(data[0]) == 0 {
		return []int{}
	}

	numFeatures := len(data[0])
	featureNames := []string{"Name", "Passport", "Snils", "Symptoms", "Tests",
		"Doctor", "DateVis", "DateRec", "Cost", "Bank"}

	fmt.Printf("Начало отбора признаков. Всего признаков: %d\n", numFeatures)

	// Оцениваем важность каждого признака
	importanceScores := evaluateFeatureImportance(data, baseLabels, cureCfg, featureNames)

	// Сортируем признаки по важности (по убыванию)
	sort.Slice(importanceScores, func(i, j int) bool {
		return importanceScores[i].Importance > importanceScores[j].Importance
	})

	// Выбираем топ-N признаков
	selectedCount := selectOptimalFeatureCount(importanceScores)
	selectedFeatures := make([]int, selectedCount)

	for i := 0; i < selectedCount; i++ {
		selectedFeatures[i] = importanceScores[i].Index
	}

	fmt.Printf("Отобрано %d из %d признаков\n", selectedCount, numFeatures)
	fmt.Println("Рейтинг признаков по важности:")
	for i, fi := range importanceScores {
		fmt.Printf("  %d. Признак [%d - %s]: важность=%.4f\n",
			i+1, fi.Index, fi.Description, fi.Importance)
	}

	return selectedFeatures
}

// evaluateFeatureImportance оценивает важность каждого признака
func evaluateFeatureImportance(data [][]float64, baseLabels []int, cureCfg cure.CureConfig, featureNames []string) []FeatureInfo {
	numFeatures := len(data[0])
	importance := make([]FeatureInfo, numFeatures)

	// Базовое качество со всеми признаками
	fullDataLabels := cure.RunCURE(data, cureCfg)
	baseQuality := CalculateRandIndex(baseLabels, fullDataLabels)
	fmt.Printf("Базовое качество (все признаки): %.4f\n", baseQuality)

	// Оцениваем каждый признак
	for i := 0; i < numFeatures; i++ {
		// Создаем данные без i-го признака
		tempData := make([][]float64, len(data))
		for r := range data {
			tempData[r] = make([]float64, numFeatures-1)
			idx := 0
			for j := 0; j < numFeatures; j++ {
				if j != i {
					tempData[r][idx] = data[r][j]
					idx++
				}
			}
		}

		// Кластеризуем без признака
		newLabels := cure.RunCURE(tempData, cureCfg)
		qualityWithoutFeature := CalculateRandIndex(baseLabels, newLabels)

		// Важность = насколько ухудшилось качество без признака
		featureImportance := baseQuality - qualityWithoutFeature

		importance[i] = FeatureInfo{
			Index:       i,
			Importance:  featureImportance,
			Description: featureNames[i],
		}

		fmt.Printf("  Без признака [%d - %s]: качество=%.4f, важность=%.4f\n",
			i, featureNames[i], qualityWithoutFeature, featureImportance)
	}

	return importance
}

// selectOptimalFeatureCount выбирает оптимальное количество признаков
func selectOptimalFeatureCount(features []FeatureInfo) int {
	// Стратегия: берем признаки с положительной важностью
	positiveCount := 0
	for _, f := range features {
		if f.Importance > 0 {
			positiveCount++
		}
	}

	// Минимум 3 признака, максимум 70% от общего числа
	totalFeatures := len(features)
	minFeatures := 3
	if totalFeatures < 5 {
		minFeatures = 2
	}

	maxFeatures := int(float64(totalFeatures) * 0.7)

	selected := positiveCount
	if selected < minFeatures {
		selected = minFeatures
	}
	if selected > maxFeatures {
		selected = maxFeatures
	}
	if selected > totalFeatures {
		selected = totalFeatures
	}

	return selected
}

// FeatureSelectionForDeletion - специальная версия для deletion метода
func FeatureSelectionForDeletion(data [][]float64, cureCfg cure.CureConfig) []int {
	if len(data) == 0 || len(data[0]) == 0 {
		return []int{}
	}

	numFeatures := len(data[0])
	featureNames := []string{"Name", "Passport", "Snils", "Symptoms", "Tests",
		"Doctor", "DateVis", "DateRec", "Cost", "Bank"}

	fmt.Printf("Отбор признаков для deletion метода. Всего признаков: %d\n", numFeatures)

	// Для deletion метода используем внутреннюю согласованность
	importanceScores := evaluateFeatureImportanceForDeletion(data, cureCfg, featureNames)

	// Сортируем признаки по важности (по убыванию)
	sort.Slice(importanceScores, func(i, j int) bool {
		return importanceScores[i].Importance > importanceScores[j].Importance
	})

	// Выбираем топ-N признаков
	selectedCount := selectOptimalFeatureCount(importanceScores)
	selectedFeatures := make([]int, selectedCount)

	for i := 0; i < selectedCount; i++ {
		selectedFeatures[i] = importanceScores[i].Index
	}

	fmt.Printf("Отобрано %d из %d признаков\n", selectedCount, numFeatures)
	fmt.Println("Рейтинг признаков по важности:")
	for i, fi := range importanceScores {
		fmt.Printf("  %d. Признак [%d - %s]: важность=%.4f\n",
			i+1, fi.Index, fi.Description, fi.Importance)
	}

	return selectedFeatures
}

// evaluateFeatureImportanceForDeletion оценивает важность признаков для deletion метода
func evaluateFeatureImportanceForDeletion(data [][]float64, cureCfg cure.CureConfig, featureNames []string) []FeatureInfo {
	numFeatures := len(data[0])
	importance := make([]FeatureInfo, numFeatures)

	// Базовое качество со всеми признаками
	fullDataLabels := cure.RunCURE(data, cureCfg)

	// Оцениваем каждый признак
	for i := 0; i < numFeatures; i++ {
		// Создаем данные без i-го признака
		tempData := make([][]float64, len(data))
		for r := range data {
			tempData[r] = make([]float64, numFeatures-1)
			idx := 0
			for j := 0; j < numFeatures; j++ {
				if j != i {
					tempData[r][idx] = data[r][j]
					idx++
				}
			}
		}

		// Кластеризуем без признака
		newLabels := cure.RunCURE(tempData, cureCfg)

		// Для deletion метода используем внутреннюю согласованность
		// Сравниваем с кластеризацией полного набора признаков
		qualityWithoutFeature := CalculateRandIndex(fullDataLabels, newLabels)

		// Важность = насколько ухудшилась внутренняя согласованность без признака
		featureImportance := 1.0 - qualityWithoutFeature

		importance[i] = FeatureInfo{
			Index:       i,
			Importance:  featureImportance,
			Description: featureNames[i],
		}

		fmt.Printf("  Без признака [%d - %s]: внутренняя согласованность=%.4f, важность=%.4f\n",
			i, featureNames[i], qualityWithoutFeature, featureImportance)
	}

	return importance
}
