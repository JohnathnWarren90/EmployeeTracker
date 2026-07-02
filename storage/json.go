package storage

import (
	"EmployeeTracker/models"
	"encoding/json"
	"os"
	"path/filepath"
)

var (
	folder = "./UserCreation"
	file   = "users.json"
)

func CheckStorage() error {
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		err := os.MkdirAll(folder, 0755)
		if err != nil {
			return err
		}
	}

	path := filepath.Join(folder, file)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		err := os.WriteFile(path, []byte("{}"), 0644)
		if err != nil {
			return err
		}
	}
	return nil
}

func SaveUser(users map[int]models.User) error {
	data, err := json.MarshalIndent(users, "", " ")
	if err != nil {
		return err
	}

	path := filepath.Join(folder, file)
	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return err
	}

	return nil
}

func LoadUsers() (map[int]models.User, error) {
	path := filepath.Join(folder, file)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	users := make(map[int]models.User)

	if len(data) == 0 {
		return users, nil
	}

	err = json.Unmarshal(data, &users)
	if err != nil {
		return nil, err
	}

	return users, nil
}
