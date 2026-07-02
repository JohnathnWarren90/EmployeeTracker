package utils

import (
	"EmployeeTracker/models"
	"bufio"
	"strings"
	"testing"
)

func TestGetInput(t *testing.T) {
	input := "Hello World\n"

	reader := bufio.NewReader(strings.NewReader(input))

	result, err := GetInput(reader)
	if err != nil {
		t.Fatal(err)
	}

	if result != "Hello World" {
		t.Fatalf("Was expecting 'Hello World' but got: %s\n", result)
	}
}

func TestStrConvert(t *testing.T) {
	num, err := StrConvert("123")
	if err != nil {
		t.Fatal(err)
	}

	if num != 123 {
		t.Fatalf("Was expecting (123), Instead got: '%v'\n", num)
	}
}

func TestStrConvert_Invalid(t *testing.T) {
	_, err := StrConvert("Abc")
	if err == nil {
		t.Fatal("expected error but got nil")
	}
}

func TestNextIdGenerator(t *testing.T) {

	TestId := map[int]models.User{
		1: {},
		2: {},
		3: {},
		5: {},
	}

	nexID := NextIdGenerator(TestId)

	if nexID != 6 {
		t.Fatalf("Expected 6, but got: %d", nexID)
	}
}

func TestNextIdGenerator_Empty(t *testing.T) {
	user := map[int]models.User{}

	id := NextIdGenerator(user)

	if id != 1 {
		t.Fatalf("Expected 1, got: %d", id)
	}
}
