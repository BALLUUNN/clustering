package loaddata

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/tealeg/xlsx/v3"
)

// RemoveDataWithOutliers удаляет данные выбросами (матрицами) для достижения заданного процента
func RemoveDataWithOutliers(clients []Client, targetPercent float64) []Client {
	rand.Seed(time.Now().UnixNano())

	totalRecords := len(clients)
	if totalRecords == 0 {
		return clients
	}

	result := make([]Client, len(clients))
	copy(result, clients)

	fields := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	for _, fieldIdx := range fields {
		targetRemove := int(float64(totalRecords) * targetPercent / 100.0)
		removed := 0
		attempts := 0
		maxAttempts := totalRecords * 10

		for removed < targetRemove && attempts < maxAttempts {
			attempts++

			matrixSize := rand.Intn(4) + 2 
			startRow := rand.Intn(totalRecords)

			// Проверяем, не выйдем ли за границы
			if startRow+matrixSize > totalRecords {
				continue
			}

			// Удаляем данные в матрице
			for row := startRow; row < startRow+matrixSize && row < totalRecords; row++ {
				if removed >= targetRemove {
					break
				}

				// Удаляем данные в зависимости от поля
				switch fieldIdx {
				case 0:
					if result[row].FullName != "" {
						result[row].FullName = ""
						removed++
					}
				case 1:
					if result[row].PassportData != "" {
						result[row].PassportData = ""
						removed++
					}
				case 2:
					if result[row].Snils != "" {
						result[row].Snils = ""
						removed++
					}
				case 3:
					if len(result[row].Symptoms) > 0 {
						result[row].Symptoms = []string{}
						removed++
					}
				case 4:
					if result[row].Doctors != "" {
						result[row].Doctors = ""
						removed++
					}
				case 5:
					if result[row].DateOfVisit != "" {
						result[row].DateOfVisit = ""
						removed++
					}
				case 6:
					if len(result[row].Tests) > 0 {
						result[row].Tests = []string{}
						removed++
					}
				case 7:
					if result[row].DataOfReceipt != "" {
						result[row].DataOfReceipt = ""
						removed++
					}
				case 8:
					if result[row].CostOfTests != "" {
						result[row].CostOfTests = ""
						removed++
					}
				case 9:
					if result[row].NumberOfCard != "" {
						result[row].NumberOfCard = ""
						removed++
					}
				}
			}
		}
	}

	return result
}

// SaveClientsToXlsx сохраняет клиентов в xlsx файл
func SaveClientsToXlsx(clients []Client, filename string) error {
	file := xlsx.NewFile()
	sheet, err := file.AddSheet("Sheet1")
	if err != nil {
		return err
	}

	// Заголовки
	headerRow := sheet.AddRow()
	headers := []string{"Номер визита", "ФИО", "Паспорт", "СНИЛС", "Врач",
		"Дата визита", "Симптомы", "Анализы", "Дата получения",
		"Стоимость анализов", "Номер карты"}

	for _, header := range headers {
		cell := headerRow.AddCell()
		cell.Value = header
	}

	// Данные
	for i, client := range clients {
		row := sheet.AddRow()

		// Номер визита
		cell := row.AddCell()
		cell.SetInt(i + 1)

		// ФИО
		cell = row.AddCell()
		cell.Value = client.FullName

		// Паспорт
		cell = row.AddCell()
		cell.Value = client.PassportData

		// СНИЛС
		cell = row.AddCell()
		cell.Value = client.Snils

		// Врач
		cell = row.AddCell()
		cell.Value = client.Doctors

		// Дата визита
		cell = row.AddCell()
		cell.Value = client.DateOfVisit

		// Симптомы
		cell = row.AddCell()
		if len(client.Symptoms) > 0 {
			symptoms := ""
			for j, symptom := range client.Symptoms {
				if j > 0 {
					symptoms += ", "
				}
				symptoms += symptom
			}
			cell.Value = symptoms
		}

		// Анализы
		cell = row.AddCell()
		if len(client.Tests) > 0 {
			tests := ""
			for j, test := range client.Tests {
				if j > 0 {
					tests += ", "
				}
				tests += test
			}
			cell.Value = tests
		}

		// Дата получения
		cell = row.AddCell()
		cell.Value = client.DataOfReceipt

		// Стоимость анализов
		cell = row.AddCell()
		cell.Value = client.CostOfTests

		// Номер карты
		cell = row.AddCell()
		cell.Value = client.NumberOfCard
	}

	return file.Save(filename)
}

// ProcessAndSaveWithDifferentPercentages обрабатывает данные с разными процентами удаления и сохраняет
func ProcessAndSaveWithDifferentPercentages(clients []Client, baseFilename string) error {
    percentages := []float64{3, 5, 10, 20, 30}

    for _, percent := range percentages {
        // Создаем копию данных для текущего процента (всегда берем исходные для чистоты или удаляем накопительно - 
        // в вашей задаче обычно берут "удалить 3% от исходного", потом "удалить 5% от исходного")
        // Здесь мы берем исходный массив clients и удаляем из него нужный процент.
        
        clientsCopy := make([]Client, len(clients))
        copy(clientsCopy, clients)

        // Удаляем данные
        clientsCopy = RemoveDataWithOutliers(clientsCopy, percent)

        // 1. Сохраняем "человекочитаемый" xlsx с пропусками
        strFilename := fmt.Sprintf("%s_deleted_%.0f_percent.xlsx", baseFilename, percent)
        err := SaveClientsToXlsx(clientsCopy, strFilename)
        if err != nil {
            return fmt.Errorf("ошибка сохранения файла %s: %v", strFilename, err)
        }

        // 2. Сохраняем числовой xlsx (где пропуски стали нулями)
        numFilename := fmt.Sprintf("%s_deleted_%.0f_percent_numeric.xlsx", baseFilename, percent)
        err = SaveNumericToXlsx(clientsCopy, numFilename)
        if err != nil {
            return fmt.Errorf("ошибка сохранения числового файла %s: %v", numFilename, err)
        }

        fmt.Printf("Сохранено: %s и %s\n", strFilename, numFilename)
    }

    return nil
}

// GetRemovalStats возвращает статистику удаления данных
func GetRemovalStats(clients []Client) map[string]float64 {
	total := len(clients)
	if total == 0 {
		return nil
	}

	stats := make(map[string]float64)

	emptyFullName := 0
	emptyPassport := 0
	emptySnils := 0
	emptySymptoms := 0
	emptyDoctors := 0
	emptyDateOfVisit := 0
	emptyTests := 0
	emptyDataOfReceipt := 0
	emptyCostOfTests := 0
	emptyNumberOfCard := 0

	for _, c := range clients {
		if c.FullName == "" {
			emptyFullName++
		}
		if c.PassportData == "" {
			emptyPassport++
		}
		if c.Snils == "" {
			emptySnils++
		}
		if len(c.Symptoms) == 0 {
			emptySymptoms++
		}
		if c.Doctors == "" {
			emptyDoctors++
		}
		if c.DateOfVisit == "" {
			emptyDateOfVisit++
		}
		if len(c.Tests) == 0 {
			emptyTests++
		}
		if c.DataOfReceipt == "" {
			emptyDataOfReceipt++
		}
		if c.CostOfTests == "" {
			emptyCostOfTests++
		}
		if c.NumberOfCard == "" {
			emptyNumberOfCard++
		}
	}

	stats["FullName"] = float64(emptyFullName) / float64(total) * 100
	stats["PassportData"] = float64(emptyPassport) / float64(total) * 100
	stats["Snils"] = float64(emptySnils) / float64(total) * 100
	stats["Symptoms"] = float64(emptySymptoms) / float64(total) * 100
	stats["Doctors"] = float64(emptyDoctors) / float64(total) * 100
	stats["DateOfVisit"] = float64(emptyDateOfVisit) / float64(total) * 100
	stats["Tests"] = float64(emptyTests) / float64(total) * 100
	stats["DataOfReceipt"] = float64(emptyDataOfReceipt) / float64(total) * 100
	stats["CostOfTests"] = float64(emptyCostOfTests) / float64(total) * 100
	stats["NumberOfCard"] = float64(emptyNumberOfCard) / float64(total) * 100

	return stats
}
