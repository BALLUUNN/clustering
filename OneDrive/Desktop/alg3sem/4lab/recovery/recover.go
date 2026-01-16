package recovery

import (
	"math"
	"strconv"
	"strings"

	"github.com/tealeg/xlsx/v3"

	loaddata "dataset/4lab/pkg"
)

const MissingValue = -1

// LoadXlsxWithGaps загружает Excel файл, где пустые ячейки заменяются на -1
func LoadXlsxWithGaps(filename string) ([]loaddata.NumericClient, error) {
	file, err := xlsx.OpenFile(filename)
	if err != nil {
		return nil, err
	}

	sheet := file.Sheets[0]
	var clients []loaddata.NumericClient

	// Начинаем с 1, чтобы пропустить заголовок
	for i := 1; i < sheet.MaxRow; i++ {
		row, err := sheet.Row(i)
		if err != nil {
			continue
		}

		nc := loaddata.NumericClient{}

		// Вспомогательная функция парсинга ячейки
		getInt := func(colIdx int) int {
			// Получаем ячейку по индексу
			cell := row.GetCell(colIdx)
			if cell == nil {
				return MissingValue
			}

			valStr := strings.TrimSpace(cell.String())
			if valStr == "" {
				return MissingValue
			}

			// Cost может быть float64, но мы его приводим к int, как и в исходном коде
			if colIdx == 8 {
				fVal, err := cell.Float()
				if err == nil {
					return int(math.Round(fVal))
				}
			}

			val, err := strconv.Atoi(valStr)
			if err != nil {
				return MissingValue
			}
			return val
		}

		nc.NameNum = getInt(0)
		nc.PassportNum = getInt(1)
		nc.SnilsNum = getInt(2)
		nc.SymptomsNum = getInt(3)
		nc.TestsNum = getInt(4)
		nc.DoctorDept = getInt(5)
		nc.DateNum = getInt(6)
		nc.ReceiptNum = getInt(7)
		nc.CostNum = getInt(8)
		nc.CardNum = getInt(9)

		clients = append(clients, nc)
	}

	return clients, nil
}

// RestoreByDeletion (Listwise Deletion) - удаляет строки, где есть хотя бы один пропуск
func RestoreByDeletion(data []loaddata.NumericClient) []loaddata.NumericClient {
	var restored []loaddata.NumericClient

	for _, c := range data {
		// Если хотя бы одно поле равно MissingValue (-1), пропускаем строку
		if c.NameNum == MissingValue ||
			c.PassportNum == MissingValue ||
			c.SnilsNum == MissingValue ||
			c.SymptomsNum == MissingValue ||
			c.TestsNum == MissingValue ||
			c.DoctorDept == MissingValue ||
			c.DateNum == MissingValue ||
			c.ReceiptNum == MissingValue ||
			c.CostNum == MissingValue ||
			c.CardNum == MissingValue {
			continue
		}
		restored = append(restored, c)
	}
	return restored
}

// RestoreByMean - заполняет пропуски средним арифметическим по столбцу
func RestoreByMean(data []loaddata.NumericClient) []loaddata.NumericClient {
	// 1. Считаем сумму и количество валидных значений для каждого столбца
	sums := make([]int, 10)
	counts := make([]int, 10)

	for _, c := range data {
		updateStats(c.NameNum, 0, sums, counts)
		updateStats(c.PassportNum, 1, sums, counts)
		updateStats(c.SnilsNum, 2, sums, counts)
		updateStats(c.SymptomsNum, 3, sums, counts)
		updateStats(c.TestsNum, 4, sums, counts)
		updateStats(c.DoctorDept, 5, sums, counts)
		updateStats(c.DateNum, 6, sums, counts)
		updateStats(c.ReceiptNum, 7, sums, counts)
		updateStats(c.CostNum, 8, sums, counts)
		updateStats(c.CardNum, 9, sums, counts)
	}

	// 2. Вычисляем средние (округляем до целого)
	means := make([]int, 10)
	for i := 0; i < 10; i++ {
		if counts[i] > 0 {
			means[i] = int(math.Round(float64(sums[i]) / float64(counts[i])))
		} else {
			means[i] = 0
		}
	}

	// 3. Создаем новый слайс и заполняем пропуски
	restored := make([]loaddata.NumericClient, len(data))
	for i, c := range data {
		res := c
		if res.NameNum == MissingValue {
			res.NameNum = means[0]
		}
		if res.PassportNum == MissingValue {
			res.PassportNum = means[1]
		}
		if res.SnilsNum == MissingValue {
			res.SnilsNum = means[2]
		}
		if res.SymptomsNum == MissingValue {
			res.SymptomsNum = means[3]
		}
		if res.TestsNum == MissingValue {
			res.TestsNum = means[4]
		}
		if res.DoctorDept == MissingValue {
			res.DoctorDept = means[5]
		}
		if res.DateNum == MissingValue {
			res.DateNum = means[6]
		}
		if res.ReceiptNum == MissingValue {
			res.ReceiptNum = means[7]
		}
		if res.CostNum == MissingValue {
			res.CostNum = means[8]
		}
		if res.CardNum == MissingValue {
			res.CardNum = means[9]
		}

		restored[i] = res
	}

	return restored
}

func updateStats(val int, idx int, sums []int, counts []int) {
	if val != MissingValue {
		sums[idx] += val
		counts[idx]++
	}
}
