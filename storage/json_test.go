package storage

import (
	"EmployeeTracker/models"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckStorage(t *testing.T) {
	err := CheckStorage()
	if err != nil {
		t.Fatal(err)
	}

	_, err = os.Stat(folder)
	if os.IsNotExist(err) {
		t.Fatal("Folder was not created")
	}

	path := filepath.Join(folder, file)

	_, err = os.Stat(path)
	if os.IsNotExist(err) {
		t.Fatal("File wasn't created")
	}
}

func TestSaveUser(t *testing.T) {

	testUser := map[int]models.User{
		1: {
			ID:        1,
			FirstName: "Testing123",
			LastName:  "Smith",
		},
	}

	err := SaveUser(testUser)
	if err != nil {
		t.Fatal(err)
	}

	savedUser, err := LoadUsers()
	if err != nil {
		t.Fatal(err)
	}

	user, exist := savedUser[1]
	if !exist {
		t.Fatal("User was'nt created")
	}

	if user.FirstName != "Testing123" {
		t.Fatal("Didn't save First name")
	}

	if user.LastName != "Smith" {
		t.Fatal("Last Name wasn't saved")
	}
}

func TestLoadUser(t *testing.T) {

	testUser := map[int]models.User{
		1: {
			FirstName: "testing123",
		},
	}

	err := SaveUser(testUser)
	if err != nil {
		t.Fatal(err)
	}

	users, err := LoadUsers()
	if err != nil {
		t.Fatal(err)
	}

	user, exist := users[1]
	if !exist {
		t.Fatal("User Not found")
	}

	if user.FirstName != "testing123" {
		t.Fatal("User has no First Name")
	}
}
