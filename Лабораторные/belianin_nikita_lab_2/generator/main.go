package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"
	"os"
	"path/filepath"
)

const DIR = "/var/data"

func Exists(name string) (bool, error) {
	_, err := os.Stat(name)

	if err == nil {
		return true, nil
	}

	if os.IsNotExist(err) {
		return false, nil
	}

	return err != nil, err
}


func CreateDirectory(dirs string) error {
	if _, err := os.Stat(dirs); os.IsNotExist(err) {
		err := os.MkdirAll(dirs, 0755)
		if err != nil {
			return err
		}
	}

	return nil
}


func CreateFileOrOpenIfExist(name string) (*os.File, error) {
	err := CreateDirectory(filepath.Dir(name))
	if err != nil {
		return nil, err
	}

	exists, err := Exists(name)

	if err != nil {
		return nil, err
	}

	if exists {
		return os.OpenFile(name, os.O_WRONLY|os.O_CREATE, 0644)
	}

	return os.Create(name)
}


func CreateFileAndWriteData(filename string, r *rand.Rand) error {
	file, err := CreateFileOrOpenIfExist(filename)

	if err != nil {
		return err
	}

	lines := r.Intn(1000) + 100

	for i := 0; i < lines; i++ {
		randomValueForLine := r.Intn(1_000)
		_, err = fmt.Fprintf(file, "%d\n", randomValueForLine)

		if err != nil {
			return err
		}
	}

	err = file.Close()

	if err != nil {
		return nil
	}

	return nil
}


func GetMD5Hash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}


// Генерирует случайное имя файла длиной от minLen до maxLen (только буквы и цифры), с расширением .txt
func GenerateRandomFilename(r *rand.Rand, minLen, maxLen int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	length := minLen + r.Intn(maxLen-minLen+1)
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[r.Intn(len(charset))]
	}
	return string(b) + ".txt"
}


func main() {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Обязательный файл для второго сервиса
	// dataFilename := filepath.Join(DIR, ".txt")
	// err := CreateFileAndWriteData(dataFilename, random)
	// if err != nil {
	// 	fmt.Println("Error creating data.txt:", err)
	// } else {
	// 	fmt.Printf("Created file %s\n", dataFilename)
	// }

	// Несколько файлов со случайными именами (длина от 9 до 15)
	for i := 0; i < 3; i++ {
		name := GenerateRandomFilename(random, 9, 15) // имя без .txt уже включает расширение
		filename := filepath.Join(DIR, name)
		err := CreateFileAndWriteData(filename, random)
		if err != nil {
			fmt.Println("Error creating random file:", err)
		} else {
			fmt.Printf("Created file %s\n", filename)
		}
	}

	// Несколько файлов с MD5-именами (длина 32 + .txt = 36)
	for i := 0; i < 5; i++ {
		hash := GetMD5Hash(fmt.Sprintf("seed-%d", i))
		filename := filepath.Join(DIR, hash+".txt")
		err := CreateFileAndWriteData(filename, random)
		if err != nil {
			fmt.Println("Error creating hash file:", err)
		} else {
			fmt.Printf("Created file %s\n", filename)
		}
	}

	fmt.Println("All files generated successfully!")
}