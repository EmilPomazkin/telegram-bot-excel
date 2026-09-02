package handlers

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

func HandleCancel(bot *tgbotapi.BotAPI, chatID int64) {
	StateStore.Clear(chatID)
	msg := tgbotapi.NewMessage(chatID, "👀 Отмена действия")
	msg.ReplyMarkup = MainKeyboard
	bot.Send(msg)
}

func checkCancel(bot *tgbotapi.BotAPI, chatID int64, text string) bool {
	if text == "❌ Отмена" {
		HandleCancel(bot, chatID)
		return true
	}
	return false
}

func checkCustomInput(bot *tgbotapi.BotAPI, chatID int64, text string) bool {
	if text == "✏️ Ввести вручную" {

		msg := tgbotapi.NewMessage(chatID, "✏️ Введите ваше значение")
		msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		bot.Send(msg)
		return true

	}
	return false
}
