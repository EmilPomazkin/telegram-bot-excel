package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"telegram-bot/handlers"
	"telegram-bot/sheets"
	"telegram-bot/storage"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ Файл .env не найден, пробуем взять токен из системы")
	}
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Panic("❌ Переменная окружения TELEGRAM_BOT_TOKEN не установлена!")
	}
	spreadsheetID := os.Getenv("SPREAD_SHEET_ID")
	if spreadsheetID == "" {
		log.Panic("❌ Переменная окружения SPREAD_SHEET_ID не установлена!")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Panic(err)
	}
	bot.Debug = true
	log.Printf("Бот %s успешно запущен!", bot.Self.UserName)
	// Создаем сервис для работы с Google Sheets (подключаемся к Google Sheets)
	sheetsService, err := sheets.NewService(context.Background(), spreadsheetID)
	if err != nil {
		log.Printf("Ошибка подключения к Sheets: %v", err)
	} else {
		log.Println("✅ Подключение к Google Sheets установлено")
		handlers.SheetsService = sheetsService // ← передаём в handlers
	}
	// Создаем обновления
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)
	// Создаем хранилище состояний
	stateStore := storage.NewStateStorage()
	handlers.StateStore = stateStore

	for update := range updates {
		if update.CallbackQuery != nil {
			data := update.CallbackQuery.Data
			chatID := update.CallbackQuery.Message.Chat.ID
			state := stateStore.Get(chatID)
			switch {
			case data == "page_next" || data == "page_prev":
				state := stateStore.Get(chatID)
				if data == "page_next" {
					deleteMsg := tgbotapi.NewDeleteMessage(chatID, update.CallbackQuery.Message.MessageID)
					if _, err := bot.Request(deleteMsg); err != nil {
						log.Printf("Ошибка удаления: %v", err)
					}
					state.TaskListPage++
					if state.IsSearchMode {
						handlers.HandleSearchResults(bot, chatID, state.TaskListPage)
					} else {
						handlers.HandleTaskList(bot, chatID, state.TaskListPage)
					}
				}
				if data == "page_prev" {
					deleteMsg := tgbotapi.NewDeleteMessage(chatID, update.CallbackQuery.Message.MessageID)
					if _, err := bot.Request(deleteMsg); err != nil {
						log.Printf("Ошибка удаления: %v", err)
					}
					state.TaskListPage--
					if state.IsSearchMode {
						handlers.HandleSearchResults(bot, chatID, state.TaskListPage)
					} else {
						handlers.HandleTaskList(bot, chatID, state.TaskListPage)
					}
				}
			case data == "list_close":
				deleteMsg := tgbotapi.NewDeleteMessage(chatID, update.CallbackQuery.Message.MessageID)
				if _, err := bot.Request(deleteMsg); err != nil {
					log.Printf("Ошибка удаления: %v", err)
				}
				state.TaskListPage = 0
				msg := tgbotapi.NewMessage(chatID, "Выходим...")
				msg.ReplyMarkup = handlers.MainKeyboard
				bot.Send(msg)
			case data == "back_to_list":
				deleteMsg := tgbotapi.NewDeleteMessage(chatID, update.CallbackQuery.Message.MessageID)
				if _, err := bot.Request(deleteMsg); err != nil {
					log.Printf("Ошибка удаления: %v", err)
				}
				if state.TaskListPage == 0 {
					state.TaskListPage = 1
				}
				if state.IsSearchMode {
					handlers.HandleSearchResults(bot, chatID, state.TaskListPage)
				} else {
					handlers.HandleTaskList(bot, chatID, state.TaskListPage)
				}
			case strings.HasPrefix(data, "checked_"):
				deleteMsg := tgbotapi.NewDeleteMessage(chatID, update.CallbackQuery.Message.MessageID)
				if _, err := bot.Request(deleteMsg); err != nil {
					log.Printf("Ошибка удаления: %v", err)
				}
				rowNumberStr := strings.TrimPrefix(data, "checked_")
				rowNumber, err := strconv.Atoi(rowNumberStr)
				if err != nil {
					log.Printf("Ошибка преобразования номера строки: %v", err)
					return
				}
				handlers.HandleCheckedTask(bot, chatID, rowNumber)
			case strings.HasPrefix(data, "view_"):
				deleteMsg := tgbotapi.NewDeleteMessage(chatID, update.CallbackQuery.Message.MessageID)
				if _, err := bot.Request(deleteMsg); err != nil {
					log.Printf("Ошибка удаления: %v", err)
				}
				rowNumberStr := strings.TrimPrefix(data, "view_")
				rowNumber, err := strconv.Atoi(rowNumberStr)
				if err != nil {
					log.Printf("Ошибка преобразования номера строки: %v", err)
					return
				}
				handlers.HandleTaskView(bot, chatID, rowNumber)
			case strings.HasPrefix(data, "delete_"):
				deleteMsg := tgbotapi.NewDeleteMessage(chatID, update.CallbackQuery.Message.MessageID)
				if _, err := bot.Request(deleteMsg); err != nil {
					log.Printf("Ошибка удаления: %v", err)
				}
				rowNumberStr := strings.TrimPrefix(data, "delete_")
				rowNumber, err := strconv.Atoi(rowNumberStr)
				if err != nil {
					log.Printf("Ошибка преобразования номера строки: %v", err)
					return
				}
				handlers.HandleTaskDelete(bot, chatID, rowNumber)
			}

			callback := tgbotapi.NewCallback(update.CallbackQuery.ID, "")
			if _, err := bot.Request(callback); err != nil {
				log.Printf("Ошибка ответа на callback: %v", err)
			}
			continue
		}

		if update.Message == nil {
			continue
		}
		chatID := update.Message.Chat.ID
		text := update.Message.Text
		state := stateStore.Get(chatID)
		if text == "📋 Список задач" {

			state.IsSearchMode = false
			if state.TaskListPage == 0 {
				state.TaskListPage = 1
			}
			handlers.HandleTaskList(bot, chatID, state.TaskListPage)
			continue
		}
		if text == "📝Создать задачу" {
			state.IsSearchMode = false
			handlers.HandleAdd(bot, update.Message)
			continue
		}
		if text == "🔍 Найти задачу" {
			handlers.HandleTaskSearch(bot, update.Message)
			continue
		}
		if text == "❌ Отмена" {
			handlers.HandleCancel(bot, chatID)
			continue
		}

		if update.Message.IsCommand() {
			command := update.Message.Command()
			switch command {
			case "start":
				handlers.HandleStart(bot, update.Message)
			}
			continue

		}
		handlers.HandleMessage(bot, update.Message)

	}
}
