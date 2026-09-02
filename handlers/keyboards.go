package handlers

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

// NumericKeyboard — ваша существующая клавиатура
// Используется для команды /start
var NumericKeyboard = tgbotapi.NewReplyKeyboard(
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("Начать"),
	),
)

// CategoryKeyboard — клавиатура для выбора категории
var MainKeyboard = tgbotapi.NewReplyKeyboard(
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("📝Создать задачу"),
		tgbotapi.NewKeyboardButton("📋 Список задач"),
	),
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("🔍 Найти задачу"),
	),
)

// CategoryKeyboard — клавиатура для выбора категории
var CategoryKeyboard = tgbotapi.NewReplyKeyboard(
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("📁 Работа"),
		tgbotapi.NewKeyboardButton("🏠 Дом"),
	),
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("💊 Здоровье"),
		tgbotapi.NewKeyboardButton("🎉 Развлечения"),
	),
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("✏️ Ввести вручную"),
	),
)

// FromKeyboard — клавиатура для выбора "от кого"
var FromKeyboard = tgbotapi.NewReplyKeyboard(
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("👤 Эмиль"),
		tgbotapi.NewKeyboardButton("👤 Вика"),
	),
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("✏️ Ввести вручную"),
		tgbotapi.NewKeyboardButton("❌ Отмена"),
	),
)

// ToKeyboard — клавиатура для выбора "кому"
var ToKeyboard = tgbotapi.NewReplyKeyboard(
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("👤 Эмиль"),
		tgbotapi.NewKeyboardButton("👤 Вика"),
	),
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("🐱 Барсик"),
		tgbotapi.NewKeyboardButton("🐶 Боба"),
	),
	tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("✏️ Ввести вручную"),
		tgbotapi.NewKeyboardButton("❌ Отмена"),
	),
)

// RemoveKeyboard — убирает клавиатуру
var RemoveKeyboard = tgbotapi.NewRemoveKeyboard(true)
