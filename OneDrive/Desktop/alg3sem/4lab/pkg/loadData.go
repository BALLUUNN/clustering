package loaddata

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/tealeg/xlsx/v3"
)

const xlsxPath = `C:\Users\Вова\OneDrive\Desktop\alg3sem\1lab\src`

type Client struct {
	FullName      string
	PassportData  string
	Snils         string
	Symptoms      []string
	Doctors       string
	DateOfVisit   string
	Tests         []string
	DataOfReceipt string
	CostOfTests   string
	NumberOfCard  string
	VisitNumber   int
}

func parseXlsx(filename string) ([]Client, error) {
	file, err := xlsx.OpenFile(filename)
	if err != nil {
		return nil, err
	}

	sheet := file.Sheets[0]
	result := make([]Client, 0, sheet.MaxRow)

	err = sheet.ForEachRow(func(row *xlsx.Row) error {
		if row.GetCoordinate() == 0 {
			return nil
		}

		var c Client
		colIdx := 0

		err := row.ForEachCell(func(cell *xlsx.Cell) error {
			if colIdx > 10 {
				return nil
			}

			value := strings.TrimSpace(cell.String())

			switch colIdx {
			case 0:
			case 1:
				c.FullName = value
			case 2:
				c.PassportData = value
			case 3:
				c.Snils = value
			case 4:
				c.Doctors = value
			case 5:
				c.DateOfVisit = value
			case 6:
				if value != "" {
					symptoms := strings.Split(value, ",")
					for i, symptom := range symptoms {
						symptoms[i] = strings.TrimSpace(symptom)
					}
					c.Symptoms = symptoms
				}
			case 7:
				if value != "" {
					tests := strings.Split(value, ",")
					for i, test := range tests {
						tests[i] = strings.TrimSpace(test)
					}
					c.Tests = tests
				}
			case 8:
				c.DataOfReceipt = value
			case 9:
				c.CostOfTests = value
			case 10:
				c.NumberOfCard = value
			}
			colIdx++
			return nil
		})

		if err != nil {
			return err
		}

		result = append(result, c)
		return nil
	})

	if err != nil {
		return nil, err
	}
	return result, nil
}

func findAndParseFile(suffix string) ([]Client, error) {
	var targetFile string
	err := filepath.Walk(xlsxPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), suffix) {
			targetFile = path
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	if targetFile == "" {
		return nil, fmt.Errorf("файл с суффиксом %s не найден", suffix)
	}

	log.Printf("Используется файл: %s", targetFile)
	return parseXlsx(targetFile)
}

// GetData30000 загружает данные из файла, заканчивающегося на 30000.xlsx
func GetData30000() ([]Client, error) {
	return findAndParseFile("30000.xlsx")
}

// GetData75000 загружает данные из файла, заканчивающегося на 75000.xlsx
func GetData75000() ([]Client, error) {
	return findAndParseFile("75000.xlsx")
}

// GetData250000 загружает данные из файла, заканчивающегося на 250000.xlsx
func GetData250000() ([]Client, error) {
	return findAndParseFile("250000.xlsx")
}
