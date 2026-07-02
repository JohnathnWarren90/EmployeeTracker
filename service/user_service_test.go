package service

import (
	"EmployeeTracker/storage"
	"testing"
)

// Test 1 Worked
func TestCreateUser(t *testing.T) {
	users, err := CreateUser("John", "Warren")

	if err != nil {
		t.Fatal(err)
	}

	if users[1].FirstName != "John" {
		t.Fatal("User Was not created")
	}
}

func TestViewUsers(t *testing.T) {
	user, err := storage.LoadUsers()
	if err != nil {
		t.Fatal(err)
	}

	if user == nil {
		t.Fatal("expected users. Instead got NIL")
	}

	if len(user) == 0 {
		t.Fatal("was expecting users. Instead found zero users!")
	}
}

func TestUpdateUsers(t *testing.T) {
	data, err := UpdateUser(1, "John", "Warren")

	if err != nil {
		t.Fatalf("user failed to update. Heres Why: %v\n", err)
	}

	if data[1].FirstName != "John" || data[1].LastName != "Warren" {
		t.Fatal("User wasn't updated")
	}

}

func TestAssignRole(t *testing.T) {
	err := AssignRole(1, "Admin")
	if err != nil {
		t.Fatal(err)
	}

	user, err := storage.LoadUsers()
	if err != nil {
		t.Fatal(err)
	}

	if user[1].Role != "Admin" {
		t.Fatal("Role was never assigned.")
	}
}

func TestAssignShift(t *testing.T) {
	err := AssignShift(1, "1st Shift")
	if err != nil {
		t.Fatal(err)
	}

	users, err := storage.LoadUsers()
	if err != nil {
		t.Fatal(err)
	}

	user, exist := users[1]
	if !exist {
		t.Fatal("User doesn't exist")
	}

	if len(user.Shift) == 0 {
		t.Fatal("shift was not assigned")
	}

	if user.Shift[0] != "1st Shift" {
		t.Fatal("Wrong Shift Assigned")
	}
}

func TestDeletingUsers(t *testing.T) {
	users, err := storage.LoadUsers()
	if err != nil {
		t.Fatal(err)
	}

	initialLen := len(users)

	err = DeleteUser(users, 1)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := storage.LoadUsers()
	if err != nil {
		t.Fatal(err)
	}

	if len(updated) == initialLen {
		t.Fatal("user was never deleted")
	}

	if _, exist := updated[1]; exist {
		t.Fatal("User[1].id was not deleted")
	}

}
