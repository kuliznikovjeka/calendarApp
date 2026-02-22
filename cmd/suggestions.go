package cmd

import "github.com/c-bata/go-prompt"

var suggestions = []prompt.Suggest{
	{Text: cmdAdd, Description: "Добавить событие"},
	{Text: cmdList, Description: "Показать все события"},
	{Text: cmdUpdate, Description: "Редактировать событие"},
	{Text: cmdRemove, Description: "Удалить событие"},
	{Text: cmdAddRemind, Description: "Добавить напоминание к событию"},
	{Text: cmdHelp, Description: "Показать справку"},
	{Text: cmdExit, Description: "Выйти из программы"},
}