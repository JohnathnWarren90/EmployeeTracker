package utils

import (
	"EmployeeTracker/models"
	"bufio"
	"strconv"
	"strings"
)

func GetInput(reader *bufio.Reader) (string, error) {
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(input), nil
}

func StrConvert(input string) (int, error) {
	num, err := strconv.Atoi(input)
	if err != nil {
		return 0, err
	}

	return num, nil
}

func NextIdGenerator(user map[int]models.User) int {
	max := 0

	for id := range user {
		if id > max {
			max = id
		}
	}
	return max + 1
}
