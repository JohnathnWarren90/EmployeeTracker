package cmd

import (
	"EmployeeTracker/models"
	"EmployeeTracker/service"
	"EmployeeTracker/utils"
	"bufio"
	"fmt"
	"os"
	"strings"
)

/*
	How tool works:

{"0. APPNAME, 1. create, [FOUND IN SWITCH: (2. new)]}
{"0. APPNAME, 1. view, [FOUND IN SWITCH: (2. users/ logs/ reports)]"}
{"0. APPNAME, 1. update, [FOUND IN SWITCH: (2. user)]"}
{"0. APPNAME, 1. del, [FOUND IN SWITCH: (2. userID)]"}
*/
func COMMAND() {
	reader := bufio.NewReader(os.Stdin)

	if len(os.Args) < 2 {
		fmt.Println("Missing Arguments")
		return
	}

	command := strings.ToLower(os.Args[1])

	switch command {
	case "create":
		if len(os.Args) < 3 {
			fmt.Println("Missing Action Argument")
			return
		}

		action := strings.ToLower(os.Args[2])

		switch action {
		case "new":
			fmt.Print("First Name: ")
			first_name, err := utils.GetInput(reader)
			if err != nil {
				fmt.Println(err)
				return
			}

			fmt.Print("Last Name: ")
			last_name, err := utils.GetInput(reader)
			if err != nil {
				fmt.Println(err)
				return
			}

			_, err = service.CreateUser(first_name, last_name)
			if err != nil {
				fmt.Println(err)
				return
			}

			fmt.Println("User Was Created!")

		default:
			fmt.Println("Unknown Action Argument")
			return
		}

	case "view":
		userlist := service.ViewUsers()

		for _, user := range userlist {
			fmt.Printf("ID: %d\nName: %s %s\nRole: %s\nShift: %s\n",
				user.ID, user.FirstName, user.LastName, user.Role, user.Shift)
		}

	case "assign":
		if len(os.Args) < 3 {
			fmt.Println("Missing Action Argument")
			return
		}

		action := strings.ToLower(os.Args[2])

		switch action {
		case "shift":
			service.ViewUsers()

			fmt.Print("Select Id: ")
			input, err := utils.GetInput(reader)
			if err != nil {
				fmt.Println(err)
				return
			}
			SelectedID, err := utils.StrConvert(input)
			if err != nil {
				fmt.Println(err)
				return
			}

			fmt.Println("Assign Shift: (1st/2nd/3rd)")
			fmt.Print(">> ")
			shiftInput, err := utils.GetInput(reader)
			if err != nil {
				fmt.Println(err)
				return
			}

			shift := models.Shift(strings.ToLower(shiftInput))

			err = service.AssignShift(SelectedID, shift)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println("Shift Assigned!")

		case "role":
			service.ViewUsers()

			fmt.Print("Select Id: ")
			input, err := utils.GetInput(reader)
			if err != nil {
				fmt.Println(err)
				return
			}
			SelectedID, err := utils.StrConvert(input)
			if err != nil {
				fmt.Println(err)
				return
			}

			fmt.Print("Assign Role: ")
			role, err := utils.GetInput(reader)
			if err != nil {
				fmt.Println(err)
				return
			}

			err = service.AssignRole(SelectedID, role)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println("Role Assigned!")

		default:
			fmt.Println("Unknown Action Argument")
			return
		}

	case "update":
		service.ViewUsers()

		fmt.Print("Select Id: ")
		input, err := utils.GetInput(reader)
		if err != nil {
			fmt.Println(err)
			return
		}
		SelectedID, err := utils.StrConvert(input)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Print("First Name: ")
		first_name, err := utils.GetInput(reader)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Print("Last Name: ")
		last_name, err := utils.GetInput(reader)
		if err != nil {
			fmt.Println(err)
			return
		}

		_, err = service.UpdateUser(SelectedID, first_name, last_name)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("User Updated!")

	case "del":
		users := service.ViewUsers()

		fmt.Print("Select Id: ")
		input, err := utils.GetInput(reader)
		if err != nil {
			fmt.Println(err)
			return
		}
		SelectedID, err := utils.StrConvert(input)
		if err != nil {
			fmt.Println(err)
			return
		}

		err = service.DeleteUser(users, SelectedID)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("User Deleted!")

	default:
		fmt.Println("Unknown command")
		return
	}
}
