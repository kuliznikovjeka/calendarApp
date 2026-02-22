package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
	"github.com/kuliznikovjeka/calendarApp/calendar"
	"github.com/kuliznikovjeka/calendarApp/logger"
	"github.com/kuliznikovjeka/calendarApp/priority"
	"github.com/kuliznikovjeka/calendarApp/storage"
)

type Cmd struct {
	calendar *calendar.Calendar
	storage  storage.Store
}

func NewCmd(_calendar *calendar.Calendar, _storage storage.Store) *Cmd {
	return &Cmd{
		calendar: _calendar,
		storage:  _storage,
	}
}

func (c *Cmd) executor(input string) {
	fmt.Printf(msgPrompt, input)
	logger.Info(fmt.Sprintf(logCommandReceived, input))

	parts, err := shlex.Split(input)
	if err != nil {
		msg := getUserFriendlyMessage(err)
		fmt.Println(msg)
		logger.Error(fmt.Sprintf(logParseError, err))
		return
	}

	if len(parts) < 1 {
		fmt.Println(msgAvailableFormatsAndCommands)
		c.showAllCommands()
		return
	}

	cmd := strings.ToLower(parts[0])

	switch cmd {
	case cmdAdd:
		if len(parts) != 4 {
			msg := fmt.Sprintf(msgFormatAdd, cmdAdd)
			fmt.Print(msg)
			logger.Error(fmt.Sprintf(logInvalidArgsAdd, len(parts)))
			return
		}

		title := parts[1]
		date := parts[2]
		priority := priority.Priority(parts[3])

		logger.Info(fmt.Sprintf(logAddingEvent, title, date, priority))
		event, err := c.calendar.AddEvent(title, date, priority)
		if err != nil {
			fmt.Println(getUserFriendlyMessage(err))
			logger.Error(fmt.Sprintf(logEventAddError, err))
		} else {
			msg := fmt.Sprintf(msgEventAdded, event.Title)
			fmt.Print(msg)
			logger.Info(fmt.Sprintf(logEventAddedSuccess, event.Title, event.ID))
		}

	case cmdAddRemind:
		if len(parts) != 4 {
			msg := fmt.Sprintf(msgFormatAddRemind, cmdAddRemind)
			fmt.Print(msg)
			logger.Error(fmt.Sprintf(logInvalidArgsAddRemind, len(parts)))
			return
		}

		id := parts[1]
		message := parts[2]
		at := parts[3]

		logger.Info(fmt.Sprintf(logAddingReminder, id, message, at))
		err := c.calendar.SetEventReminder(id, message, at)
		if err != nil {
			fmt.Println(getUserFriendlyMessage(err))
			logger.Error(fmt.Sprintf(logReminderAddError, err))
		} else {
			fmt.Println(msgReminderAdded)
			logger.Info(fmt.Sprintf(logReminderAddedSuccess, id))
		}

	case cmdRemove:
		if len(parts) != 2 {
			msg := fmt.Sprintf(msgFormatRemove, cmdRemove)
			fmt.Print(msg)
			logger.Error(fmt.Sprintf(logInvalidArgsRemove, len(parts)))
			return
		}

		id := parts[1]
		logger.Info(fmt.Sprintf(logRemovingEvent, id))
		err := c.calendar.DeleteEvent(id)
		if err != nil {
			fmt.Println(getUserFriendlyMessage(err))
			logger.Error(fmt.Sprintf(logEventRemoveError, err))
		} else {
			msg := fmt.Sprintf(msgEventDeleted, id)
			fmt.Print(msg)
			logger.Info(fmt.Sprintf(logEventRemovedSuccess, id))
		}

	case cmdUpdate:
		if len(parts) != 5 {
			msg := fmt.Sprintf(msgFormatUpdate, cmdUpdate)
			fmt.Print(msg)
			logger.Error(fmt.Sprintf(logInvalidArgsUpdate, len(parts)))
			return
		}

		id := parts[1]
		title := parts[2]
		date := parts[3]
		priority := priority.Priority(parts[4])

		logger.Info(fmt.Sprintf(logUpdatingEvent, id, title, date, priority))
		err := c.calendar.EditEvent(id, title, date, priority)
		if err != nil {
			fmt.Println(getUserFriendlyMessage(err))
			logger.Error(fmt.Sprintf(logEventUpdateError, err))
		} else {
			fmt.Println(msgEventUpdated)
			logger.Info(fmt.Sprintf(logEventUpdatedSuccess, id))
		}

	case cmdList:
		if len(parts) != 1 {
			msg := fmt.Sprintf(msgFormatList, cmdList)
			fmt.Print(msg)
			logger.Error(fmt.Sprintf(logInvalidArgsList, len(parts)))
			return
		}
		logger.Info(logShowingList)
		c.calendar.ShowEvents()

	case cmdHelp:
		if len(parts) != 1 {
			msg := fmt.Sprintf(msgFormatHelp, cmdHelp)
			fmt.Print(msg)
			logger.Error(fmt.Sprintf(logInvalidArgsHelp, len(parts)))
			return
		}
		logger.Info(logShowingHelp)
		c.showAllCommands()

	case cmdExit:
		logger.Info(logExitStarted)
		errCalendarSave := c.calendar.Save()
		if errCalendarSave != nil {
			fmt.Println(getUserFriendlyMessage(errCalendarSave))
			logger.Error(fmt.Sprintf(logCalendarSaveError, errCalendarSave))
		} else {
			logger.Info(logCalendarSaved)
		}

		close(c.calendar.Notification)
		logger.System(logAppTerminated)
		os.Exit(0)
	default:
		fmt.Println(msgUnknownCommand)
		msg := fmt.Sprintf(msgEnterHelpForCommands, cmdHelp)
		fmt.Print(msg)
		logger.Error(fmt.Sprintf(logUnknownCommand, cmd))
	}
}

func (cmd *Cmd) completer(document prompt.Document) []prompt.Suggest {
	return prompt.FilterHasPrefix(suggestions, document.GetWordBeforeCursor(), true)
}

func (cmd *Cmd) Run() {
	logger.System(logCmdInterfaceStarted)

	go func() {
		for msg := range cmd.calendar.Notification {
			reminderMsg := fmt.Sprintf(msgReminder, msg)
			fmt.Print(reminderMsg)
			logger.Info(fmt.Sprintf(logReminderSent, msg))
		}
	}()

	p := prompt.New(cmd.executor, cmd.completer, prompt.OptionPrefix("> "))
	p.Run()

}
