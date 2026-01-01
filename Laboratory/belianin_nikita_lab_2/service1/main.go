// Назначение: Ищет в каталоге /var/data файл с самым коротким именем и копирует его 
// содержимое в /var/result/data.txt. 

// На входе: файлы в /var/data (монтируется из хоста)
// На выход: /var/result/data.txt


package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)


func main() {
	// Определим пути по заданию (входную и выходную директории)
	const dataDir = "/var/data"
	const resultDir = "/var/result"

	// Полный путь к результату
	resultFile := filepath.Join(resultDir, "data.txt")

	// Проверка, что директория существует
	if errorDir := os.MkdirAll(resultDir, 0755); errorDir != nil {
		fmt.Fprintf(os.Stderr, "Ошибка создания директории %s: %v\n", resultDir, errorDir)
		os.Exit(1)
	}

	// Считываем список файлов в /var/data
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка чтения директории %s: %v\n",dataDir, err)
		os.Exit(1)
	}

	// Если файлов нет, то всё завершим
	if len(entries) == 0 {
		fmt.Println("Нет файлов в /var/data. Нечего на тут этого самого делать")
		os.Exit(0)
	}

	// Ищем файл с самым коротким именем (игнорируем поддиректории)
	//var shortestEntry os.DirEntry
	shortestName := ""

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		// Если имя короче текущего, обновляем на новый файл
		if shortestName == "" || len(name) < len(shortestName) {
			shortestName = name
			// shortestEntry = entry
		}
	}

	// Формируем полный путь к исходному файлу
	srcPath := filepath.Join(dataDir, shortestName)

	// Создадим выходной файл для записи
	dstFile, err := os.Create(resultFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось создать файл %s: %v\n", resultFile, err)
		os.Exit(1)
	}

	// Гарантируем закрытие файла
	defer dstFile.Close()


	// Открываем исходник для чтения 
	srcFile, err := os.Open(srcPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось открыть файл %s: %v\n", srcPath, err)
		os.Exit(1)
	}

	defer srcFile.Close()

	// Копируем всё содержимое из File в dstFile
	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось скопировать данные %v\n", err)
		os.Exit(1)
	}

	// Успешное завершение с информацией
	fmt.Printf("Всё успешно, супер пупер '%s' скопирован в '%s'\n", shortestName, resultFile)
}