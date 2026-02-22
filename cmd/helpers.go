package cmd

import "fmt"

func (cmd *Cmd) showAllCommands() {
	for _, value := range suggestions {
		fmt.Println(value.Text, value.Description)
	}
}
