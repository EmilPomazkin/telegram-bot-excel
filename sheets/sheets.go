package sheets

import (
	"context"
	"fmt"
	"log"
	"strings"
	"telegram-bot/storage"
	"time"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

type Service struct {
	srv           *sheets.Service
	spreadsheetID string
}

func NewService(ctx context.Context, spreadsheetID string) (*Service, error) {
	credentialsFile := "credentials.json"

	srv, err := sheets.NewService(ctx,
		option.WithCredentialsFile(credentialsFile),
		option.WithScopes(sheets.SpreadsheetsScope),
	)
	if err != nil {
		log.Printf("Ошибка подключения: %v", err)
		return nil, err
	}
	return &Service{
		srv:           srv,
		spreadsheetID: spreadsheetID,
	}, nil
}

func (s *Service) getNextEmptyRow() (int, error) {
	rangeB := "Список дел!B3:B"
	resp, err := s.srv.Spreadsheets.Values.Get(s.spreadsheetID, rangeB).Do()
	if err != nil {
		log.Printf("Ошибка получения последней строки: %v", err)
		return 0, err
	}
	for i, row := range resp.Values {
		if len(row) == 0 || row[0] == "" {
			return 3 + i, nil
		}
	}
	return 3 + len(resp.Values), nil
}

func (s *Service) AppendTask(task storage.TaskData) error {
	nextRow, err := s.getNextEmptyRow()
	if err != nil {
		return err
	}
	currentDate := time.Now().Format("02.01.2006")
	row := []interface{}{
		currentDate,
		task.Description,
		task.Category,
		task.From,
		task.To,
	}
	valueRange := &sheets.ValueRange{
		Values: [][]interface{}{row},
	}

	// Только B:F: пишем с колонки B; конец «таблицы» для Append считается по B–F, колонка A не тянет строку вниз.
	updateRange := fmt.Sprintf("Список дел!B%d:F%d", nextRow, nextRow)
	_, err = s.srv.Spreadsheets.Values.Update(
		s.spreadsheetID,
		updateRange,
		valueRange,
	).ValueInputOption("USER_ENTERED").Do()
	if err != nil {
		log.Printf("Ошибка добавления задачи: %v", err)
		return err
	}

	log.Printf("Данные добавлены. Обновлено строк: %d", nextRow)
	log.Printf("Новый диапазон: %s", updateRange)

	return nil
}

func (s *Service) GetTasks() ([]storage.TaskWithRow, error) {
	rangeB := "Список дел!A4:F"
	resp, err := s.srv.Spreadsheets.Values.Get(s.spreadsheetID, rangeB).Do()
	if err != nil {
		log.Printf("Ошибка получения задач: %v", err)
		return nil, err
	}
	taskData := make([]storage.TaskWithRow, 0, len(resp.Values))
	for i, row := range resp.Values {

		if len(row) < 6 {
			continue
		}

		taskData = append(taskData, storage.TaskWithRow{
			RowNumber: 4 + i,
			Task: storage.TaskData{
				Status:      fmt.Sprint(row[0]),
				Date:        fmt.Sprint(row[1]),
				Description: fmt.Sprint(row[2]),
				Category:    fmt.Sprint(row[3]),
				From:        fmt.Sprint(row[4]),
				To:          fmt.Sprint(row[5]),
			},
		})
	}
	return taskData, nil
}

func (s *Service) GetTasksByRow(rowNumber int) (storage.TaskData, error) {
	rangeB := fmt.Sprintf("Список дел!A%d:F%d", rowNumber, rowNumber)
	resp, err := s.srv.Spreadsheets.Values.Get(s.spreadsheetID, rangeB).Do()
	if err != nil {
		log.Printf("Ошибка получения задач: %v", err)
		return storage.TaskData{}, err
	}
	if len(resp.Values) > 0 && len(resp.Values[0]) >= 6 {
		row := resp.Values[0]
		task := storage.TaskData{
			Status:      fmt.Sprint(row[0]),
			Date:        fmt.Sprint(row[1]),
			Description: fmt.Sprint(row[2]),
			Category:    fmt.Sprint(row[3]),
			From:        fmt.Sprint(row[4]),
			To:          fmt.Sprint(row[5]),
		}
		return task, nil
	}

	return storage.TaskData{}, fmt.Errorf("строка %d пуста", rowNumber)
}

func (s *Service) DeleteTask(rowNumber int) error {
	range_ := fmt.Sprintf("Список дел!B%d:F%d", rowNumber, rowNumber)
	clearReq := &sheets.ClearValuesRequest{}
	_, err := s.srv.Spreadsheets.Values.Clear(s.spreadsheetID, range_, clearReq).Do()
	if err != nil {
		log.Printf("Ошибка удаления строки %d: %v", rowNumber, err)
		return err
	}

	log.Printf("✅ Содержимое строки %d очищено", rowNumber)
	return nil
}

func (s *Service) CheckedTask(rowNumber int) error {
	range_ := fmt.Sprintf("Список дел!A%d", rowNumber)

	valueRange := &sheets.ValueRange{
		Values: [][]interface{}{
			{true},
		},
	}
	_, err := s.srv.Spreadsheets.Values.Update(
		s.spreadsheetID,
		range_,
		valueRange,
	).ValueInputOption("USER_ENTERED").Do()
	return err
}

func (s *Service) SearchTask(query string) ([]storage.TaskWithRow, error) {
	tasklist, err := s.GetTasks()
	if err != nil {
		log.Printf("Ошибка получения списка задач при поиске: %v", err)
		return nil, err
	}
	if len(query) < 0 {
		return nil, nil
	}
	query = strings.ToLower(strings.TrimSpace(query))

	var result []storage.TaskWithRow

	for _, task := range tasklist {
		if strings.Contains(strings.ToLower(task.Task.Description), query) {
			result = append(result, task)
		}
	}
	return result, nil
}
