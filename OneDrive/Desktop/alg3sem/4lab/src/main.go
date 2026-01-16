package main

import (
	analysis "dataset/4lab/analisys"
	"dataset/4lab/cure"
	loaddata "dataset/4lab/pkg"
	"dataset/4lab/recovery"
	"dataset/4lab/stats"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/tealeg/xlsx/v3"
)

func main() {
	// Улучшенная конфигурация CURE
	cureCfg := cure.CureConfig{
		K:          5, // Увеличим количество кластеров
		NumRep:     3, // Уменьшим представителей
		Alpha:      0.3,
		SampleSize: 1000, // Увеличим выборку
	}

	fmt.Println("АНАЛИЗ ДАННЫХ С ИСПРАВЛЕННЫМ АЛГОРИТМОМ")
	fmt.Println("=======================================")

	// Создаем восстановленные файлы
	createRecoveredFilesIfNeeded()

	// Анализ оригинальных датасетов
	originalFiles := []string{"30000_numeric_full.xlsx", "75000_numeric_full.xlsx", "250000_numeric_full.xlsx"}
	originalDatasets := make(map[string][][]float64)
	originalLabels := make(map[string][]int)

	fmt.Println("\nЗАГРУЗКА ИСХОДНЫХ ДАТАСЕТОВ")
	fmt.Println("============================")

	for _, filename := range originalFiles {
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			fmt.Printf("Файл %s не найден\n", filename)
			continue
		}

		fmt.Printf("\n>>> Обработка: %s\n", filename)
		clients, err := recovery.LoadXlsxWithGaps(filename)
		if err != nil {
			log.Printf("Ошибка загрузки: %v", err)
			continue
		}

		if len(clients) == 0 {
			fmt.Printf("Файл пуст\n")
			continue
		}

		dataMatrix := convertToMatrix(clients)
		originalDatasets[filename] = dataMatrix

		// Кластеризация с улучшенными параметрами
		fmt.Printf("Кластеризация... ")
		labels := cure.RunCURE(dataMatrix, cureCfg)
		originalLabels[filename] = labels

		fmt.Printf("готово. Кластеров: %d\n", countUnique(labels))
		printBasicStats(clients, filename)
	}

	// Анализ восстановленных данных
	dirs := []string{"restored_mean", "restored_deletion"}

	for _, dir := range dirs {
		fmt.Printf("\n%s\n", strings.Repeat("=", 50))
		fmt.Printf("АНАЛИЗ: %s\n", dir)
		fmt.Printf("%s\n", strings.Repeat("=", 50))

		files, err := filepath.Glob(filepath.Join(dir, "*.xlsx"))
		if err != nil {
			log.Printf("Ошибка поиска файлов: %v", err)
			continue
		}

		if len(files) == 0 {
			fmt.Printf("В папке %s нет файлов\n", dir)
			continue
		}

		for _, filename := range files {
			analyzeRecoveredDataset(filename, originalDatasets, originalLabels, cureCfg)
		}
	}

	fmt.Println("\nАНАЛИЗ ЗАВЕРШЕН")
}

// createRecoveredFilesIfNeeded создает восстановленные файлы, если они не существуют
func createRecoveredFilesIfNeeded() {
	// Создаем директории если их нет
	os.MkdirAll("restored_mean", 0755)
	os.MkdirAll("restored_deletion", 0755)

	originalFiles := []string{"30000_numeric_full.xlsx", "75000_numeric_full.xlsx", "250000_numeric_full.xlsx"}

	for _, originalFile := range originalFiles {
		if _, err := os.Stat(originalFile); os.IsNotExist(err) {
			fmt.Printf("Оригинальный файл %s не найден, пропускаем\n", originalFile)
			continue
		}

		fmt.Printf("Обработка оригинального файла: %s\n", originalFile)

		// Загружаем исходные данные
		clients, err := recovery.LoadXlsxWithGaps(originalFile)
		if err != nil {
			log.Printf("Ошибка загрузки %s: %v", originalFile, err)
			continue
		}

		if len(clients) == 0 {
			log.Printf("Файл %s пуст", originalFile)
			continue
		}

		baseName := strings.TrimSuffix(originalFile, "_numeric_full.xlsx")

		// Восстановление методом deletion
		fmt.Printf("  Восстановление методом deletion...\n")
		restoredDeletion := recovery.RestoreByDeletion(clients)
		deletionFile := fmt.Sprintf("restored_deletion/recovered_del_%s.xlsx", baseName)
		if _, err := os.Stat(deletionFile); os.IsNotExist(err) {
			err := saveNumericClientsToXlsx(restoredDeletion, deletionFile)
			if err != nil {
				log.Printf("Ошибка сохранения %s: %v", deletionFile, err)
			} else {
				fmt.Printf("  Создан файл: %s (%d записей)\n", deletionFile, len(restoredDeletion))
			}
		} else {
			fmt.Printf("  Файл уже существует: %s\n", deletionFile)
		}

		// Восстановление методом mean
		fmt.Printf("  Восстановление методом mean...\n")
		restoredMean := recovery.RestoreByMean(clients)
		meanFile := fmt.Sprintf("restored_mean/recovered_mean_%s.xlsx", baseName)
		if _, err := os.Stat(meanFile); os.IsNotExist(err) {
			err := saveNumericClientsToXlsx(restoredMean, meanFile)
			if err != nil {
				log.Printf("Ошибка сохранения %s: %v", meanFile, err)
			} else {
				fmt.Printf("  Создан файл: %s (%d записей)\n", meanFile, len(restoredMean))
			}
		} else {
			fmt.Printf("  Файл уже существует: %s\n", meanFile)
		}
	}
}

// saveNumericClientsToXlsx сохраняет данные NumericClient в Excel файл
func saveNumericClientsToXlsx(clients []loaddata.NumericClient, filename string) error {
	file := xlsx.NewFile()
	sheet, err := file.AddSheet("Sheet1")
	if err != nil {
		return err
	}

	// Добавляем заголовки
	headerRow := sheet.AddRow()
	headers := []string{"NameNum", "PassportNum", "SnilsNum", "SymptomsNum", "TestsNum",
		"DoctorDept", "DateNum", "ReceiptNum", "CostNum", "CardNum"}

	for _, header := range headers {
		cell := headerRow.AddCell()
		cell.Value = header
	}

	// Добавляем данные
	for _, client := range clients {
		row := sheet.AddRow()
		row.AddCell().SetInt(client.NameNum)
		row.AddCell().SetInt(client.PassportNum)
		row.AddCell().SetInt(client.SnilsNum)
		row.AddCell().SetInt(client.SymptomsNum)
		row.AddCell().SetInt(client.TestsNum)
		row.AddCell().SetInt(client.DoctorDept)
		row.AddCell().SetInt(client.DateNum)
		row.AddCell().SetInt(client.ReceiptNum)
		row.AddCell().SetInt(client.CostNum)
		row.AddCell().SetInt(client.CardNum)
	}

	return file.Save(filename)
}

// analyzeRecoveredDataset анализирует восстановленный датасет
func analyzeRecoveredDataset(filename string, originalDatasets map[string][][]float64, originalLabels map[string][]int, cureCfg cure.CureConfig) {
	fmt.Printf("\n>>> Анализ: %s\n", filename)

	clients, err := recovery.LoadXlsxWithGaps(filename)
	if err != nil {
		log.Printf("Ошибка загрузки: %v", err)
		return
	}

	if len(clients) == 0 {
		fmt.Printf("Файл пуст\n")
		return
	}

	// Находим соответствующий оригинальный файл
	originalFile := findCorrespondingOriginal(filename)
	if originalFile == "" {
		fmt.Printf("Не найден оригинальный файл\n")
		return
	}

	originalData, ok1 := originalDatasets[originalFile]
	originalLabel, ok2 := originalLabels[originalFile]

	if !ok1 || !ok2 {
		fmt.Printf("Оригинальные данные не загружены\n")
		return
	}

	fmt.Printf("Сравнение с: %s\n", originalFile)

	// Преобразуем в матрицу
	recoveredMatrix := convertToMatrix(clients)

	// 1. Кластеризация восстановленных данных
	fmt.Printf("Кластеризация восстановленных данных... ")
	recoveredLabels := cure.RunCURE(recoveredMatrix, cureCfg)
	fmt.Printf("готово\n")

	// Определяем метод восстановления по имени файла
	isDeletionMethod := strings.Contains(filename, "del")

	if isDeletionMethod {
		// Для deletion метода - особый подход
		fmt.Printf("⚠️  Обнаружен метод deletion. Размеры данных различаются: оригинал=%d, восстановленный=%d\n",
			len(originalData), len(recoveredMatrix))

		// Для deletion метода не можем сравнивать с оригиналом напрямую
		// Используем только внутренний анализ
		fmt.Println("--- ОТБОР ПРИЗНАКОВ (deletion метод) ---")
		selectedFeatures := analysis.FeatureSelectionForDeletion(recoveredMatrix, cureCfg)
		fmt.Printf("✓ Отобрано признаков: %d из %d\n", len(selectedFeatures), len(recoveredMatrix[0]))

		// Кластеризация с отобранными признаками
		if len(selectedFeatures) > 0 && len(selectedFeatures) < len(recoveredMatrix[0]) {
			selectedData := createFeatureSubset(recoveredMatrix, selectedFeatures)
			fmt.Printf("Кластеризация с %d признаками... ", len(selectedFeatures))
			selectedLabels := cure.RunCURE(selectedData, cureCfg)
			fmt.Printf("готово\n")

			// Сравнение результатов (только внутреннее)
			internalRand := analysis.CalculateRandIndex(recoveredLabels, selectedLabels)
			fmt.Printf("✓ Внутренняя согласованность (полный vs с отбором): %.4f\n", internalRand)
		}
	} else {
		// Для mean метода - обычный подход
		// 2. Сравнение с оригиналом
		if len(originalLabel) == len(recoveredLabels) {
			fmt.Println("--- СРАВНЕНИЕ КЛАСТЕРИЗАЦИИ ---")
			randIndex := analysis.CalculateRandIndex(originalLabel, recoveredLabels)
			fmt.Printf("✓ Rand Index vs оригинал: %.4f\n", randIndex)
		} else {
			fmt.Printf("⚠️  Размеры меток не совпадают: оригинал=%d, восстановленный=%d. Пропускаем сравнение.\n",
				len(originalLabel), len(recoveredLabels))
		}

		// 3. Отбор признаков
		fmt.Println("--- ОТБОР ПРИЗНАКОВ ---")

		// Проверяем совпадение размеров перед отбором признаков
		if len(originalLabel) == len(recoveredMatrix) {
			selectedFeatures := analysis.FeatureSelectionDelV2(recoveredMatrix, originalLabel, cureCfg)
			fmt.Printf("✓ Отобрано признаков: %d из %d\n", len(selectedFeatures), len(recoveredMatrix[0]))

			// 4. Кластеризация с отобранными признаками
			if len(selectedFeatures) > 0 && len(selectedFeatures) < len(recoveredMatrix[0]) {
				selectedData := createFeatureSubset(recoveredMatrix, selectedFeatures)
				fmt.Printf("Кластеризация с %d признаками... ", len(selectedFeatures))
				selectedLabels := cure.RunCURE(selectedData, cureCfg)
				fmt.Printf("готово\n")

				// Сравнение результатов
				if len(originalLabel) == len(selectedLabels) {
					selectedRand := analysis.CalculateRandIndex(originalLabel, selectedLabels)
					fmt.Printf("✓ Rand Index с отбором: %.4f\n", selectedRand)
				}
				internalRand := analysis.CalculateRandIndex(recoveredLabels, selectedLabels)
				fmt.Printf("✓ Внутреннее сравнение: %.4f\n", internalRand)
			} else {
				fmt.Printf("✓ Все признаки признаны важными, отбор не требуется\n")
			}
		} else {
			fmt.Printf("⚠️  Размеры данных не совпадают для отбора признаков. Пропускаем отбор.\n")
		}
	}

	// 5. Статистика
	fmt.Println("--- СТАТИСТИКА ---")
	printComparisonStats(clients, originalFile)

	// 6. Анализ кластеризации
	fmt.Println("--- КЛАСТЕРИЗАЦИЯ ---")
	fmt.Printf("Оригинал: %d записей, %d кластеров\n", len(originalData), countUnique(originalLabel))
	fmt.Printf("Восстановлено: %d записей, %d кластеров\n", len(recoveredMatrix), countUnique(recoveredLabels))

	// 7. Анализ распределения по кластерам
	fmt.Println("--- РАСПРЕДЕЛЕНИЕ ПО КЛАСТЕРАМ ---")
	printClusterDistribution(originalLabel, "Оригинал")
	printClusterDistribution(recoveredLabels, "Восстановленный")
}

// createFeatureSubset создает подмножество данных с выбранными признаками
func createFeatureSubset(data [][]float64, features []int) [][]float64 {
	subset := make([][]float64, len(data))
	for i := range data {
		subset[i] = make([]float64, len(features))
		for j, idx := range features {
			subset[i][j] = data[i][idx]
		}
	}
	return subset
}

// printClusterDistribution выводит распределение точек по кластерам
func printClusterDistribution(labels []int, datasetName string) {
	distribution := make(map[int]int)
	for _, label := range labels {
		distribution[label]++
	}

	fmt.Printf("%s - распределение по кластерам:\n", datasetName)
	for cluster, count := range distribution {
		percentage := float64(count) / float64(len(labels)) * 100
		fmt.Printf("  Кластер %d: %d точек (%.1f%%)\n", cluster, count, percentage)
	}
}

// printBasicStats выводит базовую статистику
func printBasicStats(clients []loaddata.NumericClient, filename string) {
	fmt.Printf("Статистика %s:\n", filename)
	headers := []string{"Name", "Passport", "Snils", "Symptoms", "Tests", "Doctor", "DateVis", "DateRec", "Cost", "Bank"}

	for i, name := range headers {
		colData := getColumn(clients, i)
		validData := removeMissingValues(colData)

		if len(validData) > 0 {
			mean := stats.CalcMean(validData)
			median := stats.CalcMedian(validData)
			mode := stats.CalcMode(validData)
			fmt.Printf("  %-10s: mean=%.2f, median=%.2f, mode=%d, valid=%d/%d\n",
				name, mean, median, mode, len(validData), len(colData))
		}
	}
}

// printComparisonStats выводит статистику сравнения
func printComparisonStats(clients []loaddata.NumericClient, originalFile string) {
	originalClients, err := recovery.LoadXlsxWithGaps(originalFile)
	if err != nil {
		fmt.Printf("  Не удалось загрузить оригинал для сравнения\n")
		return
	}

	headers := []string{"Name", "Passport", "Snils", "Symptoms", "Tests", "Doctor", "DateVis", "DateRec", "Cost", "Bank"}

	fmt.Printf("  Сравнение статистик (оригинал vs восстановленный):\n")
	for i, name := range headers {
		recovCol := removeMissingValues(getColumn(clients, i))
		origCol := removeMissingValues(getColumn(originalClients, i))

		if len(recovCol) > 0 && len(origCol) > 0 {
			recovMean := stats.CalcMean(recovCol)
			origMean := stats.CalcMean(origCol)
			recovMedian := stats.CalcMedian(recovCol)
			origMedian := stats.CalcMedian(origCol)
			recovMode := stats.CalcMode(recovCol)
			origMode := stats.CalcMode(origCol)
			diff := recovMean - origMean

			fmt.Printf("  %-10s:\n", name)
			fmt.Printf("    Оригинал: mean=%.2f, median=%.2f, mode=%d\n", origMean, origMedian, origMode)
			fmt.Printf("    Восстановленный: mean=%.2f, median=%.2f, mode=%d\n", recovMean, recovMedian, recovMode)
			fmt.Printf("    Разница: mean_diff=%.2f, median_diff=%.2f, mode_diff=%d\n",
				diff, recovMedian-origMedian, recovMode-origMode)
		}
	}
}

// findCorrespondingOriginal находит соответствующий оригинальный файл
func findCorrespondingOriginal(recoveredFile string) string {
	base := filepath.Base(recoveredFile)

	// Извлекаем размер из имени файла (30000, 75000, 250000)
	for _, size := range []string{"30000", "75000", "250000"} {
		if strings.Contains(base, size) {
			return size + "_numeric_full.xlsx"
		}
	}
	return ""
}

// removeMissingValues удаляет пропущенные значения (-1) из среза
func removeMissingValues(data []int) []int {
	var result []int
	for _, v := range data {
		if v != recovery.MissingValue {
			result = append(result, v)
		}
	}
	return result
}

// countUnique считает количество уникальных кластеров
func countUnique(labels []int) int {
	unique := make(map[int]bool)
	for _, label := range labels {
		unique[label] = true
	}
	return len(unique)
}

// convertToMatrix преобразует NumericClient в матрицу float64
func convertToMatrix(clients []loaddata.NumericClient) [][]float64 {
	matrix := make([][]float64, len(clients))
	for i, c := range clients {
		matrix[i] = []float64{
			float64(c.NameNum),
			float64(c.PassportNum),
			float64(c.SnilsNum),
			float64(c.SymptomsNum),
			float64(c.TestsNum),
			float64(c.DoctorDept),
			float64(c.DateNum),
			float64(c.ReceiptNum),
			float64(c.CostNum),
			float64(c.CardNum),
		}
	}
	return matrix
}

// getColumn извлекает колонку по индексу
func getColumn(clients []loaddata.NumericClient, colIdx int) []int {
	res := make([]int, len(clients))
	for i, c := range clients {
		switch colIdx {
		case 0:
			res[i] = c.NameNum
		case 1:
			res[i] = c.PassportNum
		case 2:
			res[i] = c.SnilsNum
		case 3:
			res[i] = c.SymptomsNum
		case 4:
			res[i] = c.TestsNum
		case 5:
			res[i] = c.DoctorDept
		case 6:
			res[i] = c.DateNum
		case 7:
			res[i] = c.ReceiptNum
		case 8:
			res[i] = c.CostNum
		case 9:
			res[i] = c.CardNum
		}
	}
	return res
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
