package localstorage

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

func getDbPath() string {
	path, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return filepath.Join(path, "local.db")
}

func Save(object any) error {
	path := getDbPath()

	byteData, err := json.Marshal(object)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	f.Write(byteData)
	return nil
}

func GetAllData[T any]() (*T, error) {
	path := getDbPath()
	f, err := os.OpenFile(path, os.O_RDONLY, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rawData, err := io.ReadAll(f)
	var items T
	json.Unmarshal(rawData, &items)
	return &items, nil
}

func IsDbExists() bool {
	path := getDbPath()
	_, err := os.OpenFile(path, os.O_RDONLY, 0644)
	if err != nil {
		return false
	}
	return true
}
