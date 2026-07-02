package service

import (
	"EmployeeTracker/models"
	"EmployeeTracker/storage"
	"EmployeeTracker/utils"
	"fmt"
)

var (
	shift = []string{
		"1st Shift", "2nd Shift", "3rd Shift",
	}
	NextId = 0
)

func CreateUser(first_name, last_name string) (map[int]models.User, error) {

	err := storage.CheckStorage()
	if err != nil {
		return nil, err
	}

	user, err := storage.LoadUsers()
	if err != nil {
		return user, err
	}

	id := utils.NextIdGenerator(user)

	user[id] = models.User{
		FirstName: first_name,
		LastName:  last_name,
		ID:        id,
	}

	err = storage.SaveUser(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func ViewUsers() map[int]models.User {

	dataUsers, err := storage.LoadUsers()
	if err != nil {
		fmt.Println(err)
		return nil
	}

	return dataUsers
}

// Needs Work
func UpdateUser(selectedID int, first_name, last_name string) (map[int]models.User, error) {
	users := ViewUsers()

	user, exist := users[selectedID]
	if !exist {
		return nil, fmt.Errorf("User Doesn't Exist")
	}

	user.FirstName = first_name
	user.LastName = last_name
	users[selectedID] = user

	return users, storage.SaveUser(users)
}

func DeleteUser(user map[int]models.User, selectedID int) error {
	delete(user, selectedID)

	err := storage.SaveUser(user)
	if err != nil {
		return err
	}

	return nil
}

// Assigning User
func AssignShift(id int, shift models.Shift) error {
	users := ViewUsers()

	user, exist := users[id]
	if !exist {
		return fmt.Errorf("User Doesn't Exist")
	}

	user.Shift = append(user.Shift, shift)
	users[id] = user

	return storage.SaveUser(users)
}

func AssignRole(selectedID int, role string) error {
	users := ViewUsers()

	user, exist := users[selectedID]
	if !exist {
		return fmt.Errorf("User Doesn't Exist")
	}

	user.Role = role
	users[selectedID] = user

	return storage.SaveUser(users)
}
