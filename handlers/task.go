package handlers

import (
	"fmt"
	"log"
	"telegram-bot/sheets"
	"telegram-bot/storage"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var (
	StateStore    *storage.StateStorage
	SheetsService *sheets.Service
)

type TaskHandler struct {
	Bot *tgbotapi.BotAPI
}

func NewTaskHandler(bot *tgbotapi.BotAPI) *TaskHandler {
	return &TaskHandler{
		Bot: bot,
	}
}

func HandleStart(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	chatId := message.Chat.ID
	startMsg := "Привет, я бот для создания дел"

	msg := tgbotapi.NewMessage(chatId, startMsg)
	msg.ReplyMarkup = MainKeyboard
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Ошибка отправки /start: %v", err)
	}
}

func HandleAdd(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	chatId := message.Chat.ID
	startMsg := "Введите описание задачи"

	state := StateStore.Get(chatId)

	state.Step = 1
	state.TaskData = storage.TaskData{}
	msg := tgbotapi.NewMessage(chatId, startMsg)
	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Ошибка отправки /start: %v", err)
	}
}

func HandleMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	chatID := message.Chat.ID
	text := message.Text

	state := StateStore.Get(chatID)

	switch state.Step {
	case 0:
		msg := tgbotapi.NewMessage(chatID, "Используй /add для создания задачи")
		bot.Send(msg)
		break
	case 1:
		state.TaskData.Description = text
		state.Step = 2
		msg := tgbotapi.NewMessage(chatID, "Выбери категорию")
		msg.ReplyMarkup = CategoryKeyboard
		if _, err := bot.Send(msg); err != nil {
			log.Printf("ошибка отправки: %v", err)
		}
		break
	case 2:
		if checkCancel(bot, chatID, text) {
			return
		}
		if checkCustomInput(bot, chatID, text) {
			return
		}
		state.TaskData.Category = text
		state.Step = 3
		msg := tgbotapi.NewMessage(chatID, "Постановщик")
		msg.ReplyMarkup = FromKeyboard
		if _, err := bot.Send(msg); err != nil {
			log.Printf("ошибка отправки: %v", err)
		}
		break
	case 3:
		if checkCancel(bot, chatID, text) {
			return
		}
		if checkCustomInput(bot, chatID, text) {
			return
		}
		state.TaskData.From = text
		state.Step = 4
		msg := tgbotapi.NewMessage(chatID, "Для кого")
		msg.ReplyMarkup = ToKeyboard
		if _, err := bot.Send(msg); err != nil {
			log.Printf("ошибка отправки: %v", err)
		}
		break
	case 4:
		if checkCancel(bot, chatID, text) {
			return
		}
		if checkCustomInput(bot, chatID, text) {
			return
		}
		state.TaskData.To = text
		summary := "📋 Новая задача:\n\n" +
			"Описание: " + state.TaskData.Description + "\n" +
			"Категория: " + state.TaskData.Category + "\n" +
			"Постановщик: " + state.TaskData.From + "\n" +
			"Для кого: " + state.TaskData.To

		msg := tgbotapi.NewMessage(chatID, summary)
		if _, err := bot.Send(msg); err != nil {
			log.Printf("ошибка отправки: %v", err)
		}
		if SheetsService != nil {
			err := SheetsService.AppendTask(state.TaskData)
			if err != nil {
				log.Printf("Ошибка добавления задачи: %v", err)
			} else {
				msg2 := tgbotapi.NewMessage(chatID, "✅ Задача сохранена в Google Sheets!")
				msg2.ReplyMarkup = MainKeyboard
				if _, err := bot.Send(msg2); err != nil {
					log.Printf("ошибка отправки: %v", err)
				}
			}
		} else {
			msg2 := tgbotapi.NewMessage(chatID, "❌ Нет подключения к Google Sheets")
			msg2.ReplyMarkup = MainKeyboard
			if _, err := bot.Send(msg2); err != nil {
				log.Printf("ошибка отправки: %v", err)
			}
		}

		StateStore.Clear(chatID)
		break
	case 10:
		if checkCancel(bot, chatID, text) {
			return
		}
		state.SearchQuery = text
		state.IsSearchMode = true
		state.TaskListPage = 1
		HandleSearchResults(bot, chatID, 1)
		state.Step = 0
		break
	}
}

func HandleTaskList(bot *tgbotapi.BotAPI, chatID int64, page int) {
	taskList, err := SheetsService.GetTasks()
	if err != nil {
		log.Printf("ошибка получения данных: %v", err)
	}
	if len(taskList) == 0 {
		msg := tgbotapi.NewMessage(chatID, "❌ Задач нет")
		msg.ReplyMarkup = MainKeyboard
		StateStore.Clear(chatID)
		if _, err := bot.Send(msg); err != nil {
			log.Printf("ошибка отправки: %v", err)
		}
		return
	}

	totalTasks := len(taskList)
	tasksPerPage := 5
	totalPages := (totalTasks + tasksPerPage - 1) / tasksPerPage
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	startIndex := (page - 1) * tasksPerPage
	endIndex := min(startIndex+tasksPerPage, totalTasks)
	pageTasks := taskList[startIndex:endIndex]

	var rows [][]tgbotapi.InlineKeyboardButton

	for _, task := range pageTasks {
		if len(task.Task.Description) >= 30 {
			task.Task.Description = task.Task.Description[:30] + "..."
		}
		status := ""
		if task.Task.Status == "TRUE" {
			status = "✅"
		}
		button := tgbotapi.NewInlineKeyboardButtonData(status+task.Task.Description, fmt.Sprintf("view_%d", task.RowNumber))

		row := []tgbotapi.InlineKeyboardButton{button}

		rows = append(rows, row)
	}

	navRow := []tgbotapi.InlineKeyboardButton{}

	if page > 1 {
		navRow = append(navRow, tgbotapi.NewInlineKeyboardButtonData("◀️ Назад", "page_prev"))
	}
	if page < totalPages {
		navRow = append(navRow, tgbotapi.NewInlineKeyboardButtonData("Вперед ▶️", "page_next"))
	}
	rows = append(rows, navRow)

	keyboard := tgbotapi.NewInlineKeyboardMarkup(rows...)

	// Текст сообщения
	text := fmt.Sprintf("📋 Список задач (страница %d/%d):", page, totalPages)
	// Создаём и отправляем сообщение
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Printf("ошибка отправки списка: %v", err)
	}
}

func HandleTaskView(bot *tgbotapi.BotAPI, chatID int64, rowNumber int) {
	task, err := SheetsService.GetTasksByRow(rowNumber)
	if err != nil {
		log.Printf("ошибка получения данных: %v", err)
	}
	if task.Status == "TRUE" {
		task.Status = "✅ Выполнено"
	} else {
		task.Status = "❌ Не выполнено"
	}
	text := "📌 ЗАДАЧА\n\n" +
		"🔍 Статус: " + task.Status + "\n" +
		"📅 Дата: " + task.Date + "\n" +
		"📝 Описание: " + task.Description + "\n" +
		"📂 Категория: " + task.Category + "\n" +
		"👤 Постановщик: " + task.From + "\n" +
		"👥 Для кого: " + task.To

	var keyboardRows [][]tgbotapi.InlineKeyboardButton
	if task.Status != "✅ Выполнено" {
		keyboardRows = append(keyboardRows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✅ Отметить как выполненной", fmt.Sprintf("checked_%d", rowNumber)),
		))
	}
	keyboardRows = append(keyboardRows,
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✏️ Редактировать", fmt.Sprintf("edit_%d", rowNumber)),
			tgbotapi.NewInlineKeyboardButtonData("❌ Удалить", fmt.Sprintf("delete_%d", rowNumber)),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🔙 Назад к списку", "back_to_list"),
		),
	)
	keyboard := tgbotapi.NewInlineKeyboardMarkup(keyboardRows...)
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboard
	if _, err := bot.Send(msg); err != nil {
		log.Printf("ошибка отправки списка: %v", err)
	}
}

func HandleTaskDelete(bot *tgbotapi.BotAPI, chatID int64, rowNumber int) {
	err := SheetsService.DeleteTask(rowNumber)
	if err != nil {
		text := "❌ Не удалось удалить задачу"
		msg := tgbotapi.NewMessage(chatID, text)
		if _, err := bot.Send(msg); err != nil {
			log.Printf("ошибка отправки: %v", err)
		}
	}
	text := "✅ Задача успешно удалена"
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := bot.Send(msg); err != nil {
		log.Printf("ошибка отправки: %v", err)
	}

	state := StateStore.Get(chatID)
	HandleTaskList(bot, chatID, state.TaskListPage)
}

func HandleCheckedTask(bot *tgbotapi.BotAPI, chatID int64, rowNumber int) {
	err := SheetsService.CheckedTask(rowNumber)
	if err != nil {
		text := "❌ Не удалось обновить статус задачи"
		msg := tgbotapi.NewMessage(chatID, text)
		if _, err := bot.Send(msg); err != nil {
			log.Printf("ошибка отправки: %v", err)
		}
	}
	text := "✅ Задача успешно отмечена выполненной"
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := bot.Send(msg); err != nil {
		log.Printf("ошибка отправки: %v", err)
	}

	HandleTaskView(bot, chatID, rowNumber)
}

func HandleTaskSearch(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	chatID := message.Chat.ID
	state := StateStore.Get(chatID)

	state.Step = 10
	state.SearchQuery = ""

	text := "✏️ Введите текст для поиска по описанию"
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(tgbotapi.NewKeyboardButtonRow(tgbotapi.NewKeyboardButton("❌ Отмена")))
	if _, err := bot.Send(msg); err != nil {
		log.Printf("ошибка отправки: %v", err)
	}
}

func HandleSearchResults(bot *tgbotapi.BotAPI, chatID int64, page int) {
	state := StateStore.Get(chatID)
	taskList, err := SheetsService.SearchTask(state.SearchQuery)
	if err != nil {
		log.Printf("ошибка получения данных: %v", err)
	}
	if len(taskList) == 0 {
		msg := tgbotapi.NewMessage(chatID, "❌ По вашему запрос ничего не найдено")
		msg.ReplyMarkup = MainKeyboard
		StateStore.Clear(chatID)
		if _, err := bot.Send(msg); err != nil {
			log.Printf("ошибка отправки: %v", err)
		}
		return
	}

	totalTasks := len(taskList)
	tasksPerPage := 5
	totalPages := (totalTasks + tasksPerPage - 1) / tasksPerPage
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	startIndex := (page - 1) * tasksPerPage
	endIndex := min(startIndex+tasksPerPage, totalTasks)
	pageTasks := taskList[startIndex:endIndex]

	var rows [][]tgbotapi.InlineKeyboardButton

	for _, task := range pageTasks {
		if len(task.Task.Description) >= 30 {
			task.Task.Description = task.Task.Description[:30] + "..."
		}
		status := ""
		if task.Task.Status == "TRUE" {
			status = "✅"
		}
		button := tgbotapi.NewInlineKeyboardButtonData(status+task.Task.Description, fmt.Sprintf("view_%d", task.RowNumber))

		row := []tgbotapi.InlineKeyboardButton{button}

		rows = append(rows, row)
	}

	navRow := []tgbotapi.InlineKeyboardButton{}

	if page > 1 {
		navRow = append(navRow, tgbotapi.NewInlineKeyboardButtonData("◀️ Назад", "page_prev"))
	}
	if page < totalPages {
		navRow = append(navRow, tgbotapi.NewInlineKeyboardButtonData("Вперед ▶️", "page_next"))
	}
	rows = append(rows, navRow)

	keyboard := tgbotapi.NewInlineKeyboardMarkup(rows...)

	// Текст сообщения
	text := fmt.Sprintf("📋 Результат поиска «%s» (страница %d/%d):", state.SearchQuery, page, totalPages)
	// Создаём и отправляем сообщение
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Printf("ошибка отправки списка: %v", err)
	}
}
