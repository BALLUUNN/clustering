package loaddata

import (
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/tealeg/xlsx/v3"
)

// bankMap для определения id банка по номеру карты
var bankMap = map[string]int{
	"сбер":      1,
	"тбанк":     2,
	"втб":       3,
	"райфайзен": 4,
}

// doctorDeptMap для определения id отделения врача
var doctorDeptMap = map[string]int{
	"Хирургическое отделение":      1,
	"Терапевтическое отделение":    2,
	"Специализированное отделение": 3,
	"Общемедицинская помощь":       4,
}

var bins = map[string]map[string][]string{
	"райфайзен": {
		"visa":       {"468704", "440507", "440508", "440509", "468705", "468706", "409731", "409732"},
		"mastercard": {"518221", "532168", "534823", "558485", "510216", "524953", "548627", "554347"},
		"мир":        {"220046", "220047", "220048"},
		"maestro":    {"676239", "676241"},
	},
	"тбанк": {
		"visa":       {"437772", "437773", "421765", "489044", "413816", "479001", "437771"},
		"mastercard": {"518901", "521324", "552140", "510621", "525475", "559972", "548999", "512834"},
		"мир":        {"220070", "220071", "220072", "220073", "220042", "220043", "220044", "220045"},
		"maestro":    {"677691"},
	},
	"сбер": {
		"visa":       {"427638", "427644", "427683", "427901", "427631", "427632", "427655", "427601", "427602"},
		"mastercard": {"546938", "546959", "546901", "546949", "555942", "546931", "522123", "521853"},
		"мир":        {"220220", "220200", "220240"},
		"maestro":    {"639002", "676196", "676281", "676295", "639003"},
	},
	"втб": {
		"visa":       {"427229", "460025", "489745", "459149", "460024", "477967", "427230", "425421"},
		"mastercard": {"520040", "549326", "545123", "554340", "548719", "548720", "548731", "548732"},
		"мир":        {"220087", "220088", "220418", "220011", "220089", "220090", "220091", "220092"},
		"maestro":    {"677187", "639005"},
	},
}

// ToNumeric преобразует клиента в строку с числовыми признаками
func (c *Client) ToNumeric(nameCount map[string]int) string {
	// 1. Имя
	nameNum := 0
	if c.FullName != "" {
		nameNum = nameCount[c.FullName]
	}

	// 2. Паспорт
	passportNum := 0
	if c.PassportData != "" {
		passportNum = generatePassportYear()
	}

	// 3. СНИЛС
	snilsNum := 0
	if c.Snils != "" {
		snilsNum = extractSnilsChecksum(c.Snils)
	}

	// 4. Симптомы
	symptomsNum := len(c.Symptoms) // Если массив пустой, вернет 0

	// 5. Анализы
	testsNum := len(c.Tests) // Если массив пустой, вернет 0

	// 6. Врач
	doctorDept := 0
	if c.Doctors != "" {
		doctorDept = doctorDeptID(c.Doctors)
	}

	// 7. Дата визита
	dateNum := 0
	if c.DateOfVisit != "" {
		dateNum = daysSince(c.DateOfVisit)
	}

	// 8. Дата получения
	receiptNum := 0
	if c.DataOfReceipt != "" {
		receiptNum = daysSince(c.DataOfReceipt)
	}

	// 9. Цена анализов
	costNum := 0
	if c.CostOfTests != "" {
		costNum = extractCost(c.CostOfTests)
	}

	// 10. Карта
	cardNum := 0
	if c.NumberOfCard != "" {
		cardNum = bankID(c.NumberOfCard)
	}

	// Формируем строку
	return strconv.Itoa(nameNum) + " " +
		strconv.Itoa(passportNum) + " " +
		strconv.Itoa(snilsNum) + " " +
		strconv.Itoa(symptomsNum) + " " +
		strconv.Itoa(testsNum) + " " +
		strconv.Itoa(doctorDept) + " " +
		strconv.Itoa(dateNum) + " " +
		strconv.Itoa(receiptNum) + " " +
		strconv.Itoa(costNum) + " " +
		strconv.Itoa(cardNum)
}

func generatePassportYear() int {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(2025-1960+1) + 1960
}

func extractSnilsChecksum(snils string) int {
	// Пример: "123-456-789 12" → 12
	parts := strings.Fields(snils)
	if len(parts) >= 2 {
		if num, err := strconv.Atoi(parts[1]); err == nil {
			return num
		}
	}
	return 0
}

func daysSince(baseStr string) int {
	layout1 := "2006-01-02T15:04:05-07:00"
	layout2 := "02.01.2006"

	var base time.Time
	var err error

	// Парсим baseStr
	base, err = time.Parse(layout1, baseStr)
	if err != nil {
		base, err = time.Parse(layout2, baseStr)
		if err != nil {
			return 0
		}
	}

	return base.Day()
}

func extractCost(cost string) int {
	cost = strings.ToLower(cost)
	cost = strings.ReplaceAll(cost, "руб.", "")
	cost = strings.ReplaceAll(cost, "руб", "")
	cost = strings.ReplaceAll(cost, "р", "")
	cost = strings.ReplaceAll(cost, " ", "")
	if num, err := strconv.Atoi(cost); err == nil {
		return num
	}
	return 0
}

// bankID возвращает id банка по BIN карты
func bankID(card string) int {
	card = strings.ReplaceAll(card, " ", "")
	if len(card) < 6 {
		return 0
	}
	bin := card[:6]
	for bank, types := range bins {
		for _, binList := range types {
			for _, b := range binList {
				if bin == b {
					return bankMap[bank]
				}
			}
		}
	}
	return 0
}

func AnonymizeDoctorGeneral(specialty string) string {
	specLower := strings.ToLower(specialty)

	switch {
	case containsAny(specLower, []string{
		// Хирургические специальности
		"хирург", "травматолог", "ортопед", "нейрохирург",
		"пластический", "сосудистый", "торакальный", "эндоваскулярный",
		"бариатрический", "челюстно-лицевой", "абдоминальный", "кардиохирург",
		"уролог", "гинеколог-хирург", "офтальмохирург", "стоматолог-хирург",
		// Добавляем часть диагностических специальностей для баланса
		"эндоскопист", "рентгенолог", "узист",
	}):
		return "Хирургическое отделение"

	case containsAny(specLower, []string{
		// Основные терапевтические специальности
		"терапевт", "кардиолог", "гастроэнтеролог", "эндокринолог",
		"пульмонолог", "нефролог", "ревматолог", "гематолог",
		// Педиатрия остается здесь
		"педиатр", "неонатолог", "детский", "подростковый",
	}):
		return "Терапевтическое отделение"

	case containsAny(specLower, []string{
		// Неврология
		"невролог", "эпилептолог", "паркинсонолог", "сомнолог",
		// Психиатрия
		"психиатр", "психотерапевт", "нарколог",
		// Онкология
		"онколог", "маммолог",
		// Репродуктивное здоровье
		"гинеколог", "репродуктолог", "акушер",
		// Дерматология
		"дерматолог", "венеролог", "трихолог",
		// Офтальмология
		"офтальмолог", "окулист",
		// ЛОР
		"оториноларинголог", "лор", "отоларинголог",
		// Интенсивная терапия
		"реаниматолог", "анестезиолог",
		// Аллергология и иммунология
		"аллерголог", "иммунолог",
		// Инфекционные заболевания
		"инфекционист",
	}):
		return "Специализированное отделение"

	case containsAny(specLower, []string{
		// Гериатрия
		"гериатр",
		// Токсикология
		"токсиколог",
		// Профпатология
		"профпатолог",
		// Диетология
		"диетолог",
		// Физиотерапия
		"физиотерапевт",
		// Общая диагностика
		"диагност",
	}):
		return "Общемедицинская помощь"

	default:
		return "Общемедицинская помощь"
	}
}

// Вспомогательная функция без изменений
func containsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if strings.Contains(s, substr) {
			return true
		}
	}
	return false
}

func doctorDeptID(doctor string) int {
	dept := AnonymizeDoctorGeneral(doctor)
	if id, ok := doctorDeptMap[dept]; ok {
		return id
	}
	return 4 // Общемедицинская помощь по умолчанию
}

// SaveNumericToXlsx сохраняет числовой датасет в xlsx
func SaveNumericToXlsx(clients []Client, filename string) error {
	nameCount := make(map[string]int)
	for _, c := range clients {
		nameCount[c.FullName]++
	}

	file := xlsx.NewFile()
	sheet, err := file.AddSheet("Sheet1")
	if err != nil {
		return err
	}

	for _, c := range clients {
		row := sheet.AddRow()
		numStr := c.ToNumeric(nameCount)
		for _, val := range strings.Split(numStr, " ") {
			cell := row.AddCell()
			cell.SetValue(val)
		}
	}

	return file.Save(filename)
}

type NumericClient struct {
	NameNum     int
	PassportNum int
	SnilsNum    int
	SymptomsNum int
	TestsNum    int
	DoctorDept  int
	DateNum     int
	ReceiptNum  int
	CostNum     int
	CardNum     int
}

// ConvertToNumericList преобразует список обычных клиентов в список числовых клиентов
func ConvertToNumericList(clients []Client) []NumericClient {
	nameCount := make(map[string]int)
	for _, c := range clients {
		nameCount[c.FullName]++
	}

	numericList := make([]NumericClient, len(clients))

	for i, c := range clients {
		nc := NumericClient{}

		nc.NameNum = nameCount[c.FullName]
		nc.PassportNum = generatePassportYear() // Ваша функция генерации
		nc.SnilsNum = extractSnilsChecksum(c.Snils)
		nc.SymptomsNum = len(c.Symptoms)
		nc.TestsNum = len(c.Tests)
		nc.DoctorDept = doctorDeptID(c.Doctors)
		nc.DateNum = daysSince(c.DateOfVisit)
		nc.ReceiptNum = daysSince(c.DataOfReceipt)
		nc.CostNum = extractCost(c.CostOfTests)
		nc.CardNum = bankID(c.NumberOfCard)

		numericList[i] = nc
	}
	return numericList
}

// RemoveFromNumericDataset удаляет данные (ставит 0) из числового набора
func RemoveFromNumericDataset(source []NumericClient, targetPercent float64) []NumericClient {
	rand.Seed(time.Now().UnixNano())

	totalRecords := len(source)
	if totalRecords == 0 {
		return source
	}

	// Создаем глубокую копию, чтобы не менять оригинал
	result := make([]NumericClient, totalRecords)
	copy(result, source)

	// Индексы полей (0..9)
	fields := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	for _, fieldIdx := range fields {
		targetRemove := int(float64(totalRecords) * targetPercent / 100.0)
		removed := 0
		attempts := 0
		maxAttempts := totalRecords * 10 // Защита от бесконечного цикла

		for removed < targetRemove && attempts < maxAttempts {
			attempts++

			// Матричное удаление (группами по 2-5 строк)
			matrixSize := rand.Intn(4) + 2
			startRow := rand.Intn(totalRecords)

			// Проход по матрице
			for row := startRow; row < startRow+matrixSize && row < totalRecords; row++ {
				if removed >= targetRemove {
					break
				}

				// Флаг, удалили ли мы что-то в этой итерации
				wasDeleted := false

				switch fieldIdx {
				case 0: // Name
					if result[row].NameNum != 0 {
						result[row].NameNum = 0
						wasDeleted = true
					}
				case 1: // Passport
					if result[row].PassportNum != 0 {
						result[row].PassportNum = 0
						wasDeleted = true
					}
				case 2: // Snils
					if result[row].SnilsNum != 0 {
						result[row].SnilsNum = 0
						wasDeleted = true
					}
				case 3: // Symptoms
					if result[row].SymptomsNum != 0 {
						result[row].SymptomsNum = 0
						wasDeleted = true
					}
				case 4: // Tests
					if result[row].TestsNum != 0 {
						result[row].TestsNum = 0
						wasDeleted = true
					}
				case 5: // DoctorDept
					if result[row].DoctorDept != 0 {
						result[row].DoctorDept = 0
						wasDeleted = true
					}
				case 6: // DateVisit
					if result[row].DateNum != 0 {
						result[row].DateNum = 0
						wasDeleted = true
					}
				case 7: // DateReceipt
					if result[row].ReceiptNum != 0 {
						result[row].ReceiptNum = 0
						wasDeleted = true
					}
				case 8: // Cost
					if result[row].CostNum != 0 {
						result[row].CostNum = 0
						wasDeleted = true
					}
				case 9: // Card (BankID)
					if result[row].CardNum != 0 {
						result[row].CardNum = 0
						wasDeleted = true
					}
				}

				if wasDeleted {
					removed++
				}
			}
		}
	}
	return result
}

// ConvertToNumeric преобразует исходные данные в числовой массив
func ConvertToNumeric(clients []Client) []NumericClient {
	// Считаем частоту имен для маппинга
	nameCount := make(map[string]int)
	for _, c := range clients {
		nameCount[c.FullName]++
	}

	numericList := make([]NumericClient, len(clients))

	for i, c := range clients {
		nc := NumericClient{}

		// Преобразуем каждое поле, используя вашу логику
		nc.NameNum = nameCount[c.FullName]
		nc.PassportNum = generatePassportYear()
		nc.SnilsNum = extractSnilsChecksum(c.Snils)
		nc.SymptomsNum = len(c.Symptoms)
		nc.TestsNum = len(c.Tests)
		nc.DoctorDept = doctorDeptID(c.Doctors)
		nc.DateNum = daysSince(c.DateOfVisit)
		nc.ReceiptNum = daysSince(c.DataOfReceipt)
		nc.CostNum = extractCost(c.CostOfTests)
		nc.CardNum = bankID(c.NumberOfCard)

		numericList[i] = nc
	}
	return numericList
}

// Вспомогательная функция: пишет число или пустую строку, если 0
func addIntOrBlank(row *xlsx.Row, value int) {
	cell := row.AddCell()
	if value == 0 {
		cell.SetString("") // Ставим пустую строку (пробел/пустота в Excel)
	} else {
		cell.SetInt(value)
	}
}

// SaveNumericStructsToXlsx — обновленная функция сохранения
func SaveNumericStructsToXlsx(nClients []NumericClient, filename string) error {
	file := xlsx.NewFile()
	sheet, err := file.AddSheet("Sheet1")
	if err != nil {
		return err
	}

	// Заголовки
	header := sheet.AddRow()
	headers := []string{"NameFreq", "PassYear", "SnilsSum", "SympCount", "TestsCount", "DocDept", "DateVisit", "DateRec", "Cost", "BankID"}
	for _, h := range headers {
		header.AddCell().SetValue(h)
	}

	// Записываем данные
	for _, nc := range nClients {
		row := sheet.AddRow()

		// Используем нашу функцию, чтобы 0 превращались в пустоту
		addIntOrBlank(row, nc.NameNum)
		addIntOrBlank(row, nc.PassportNum)
		addIntOrBlank(row, nc.SnilsNum)
		addIntOrBlank(row, nc.SymptomsNum)
		addIntOrBlank(row, nc.TestsNum)
		addIntOrBlank(row, nc.DoctorDept)
		addIntOrBlank(row, nc.DateNum)
		addIntOrBlank(row, nc.ReceiptNum)
		addIntOrBlank(row, nc.CostNum)
		addIntOrBlank(row, nc.CardNum)
	}

	return file.Save(filename)
}
