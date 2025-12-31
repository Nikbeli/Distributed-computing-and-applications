// Назначение: прочистать /var/data/data.txt, затем найти первое и последнее целое число, 
// записать их произведение в /var/result/result.txt и вывести результат на экран.

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	const inputPath = "/var/data/data.txt"
	const resultDir = "/var/result"

	resultPath := filepath.Join(resultDir, "result.txt")

	if err := os.MkdirAll(resultDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка создания %s: %v\n", resultDir, err)
		os.Exit(1)
	}

	file, err := os.Open(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось открыть %s: %v\n", inputPath, err)
		os.Exit(1)
	}

	defer file.Close()

	var numbers []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		for _, token := range strings.Fields(line) {
			if number, err := strconv.Atoi(token); err == nil {
				numbers = append(numbers, number)
			}
		}
	}

	if len(numbers) == 0 {
		fmt.Println("В файле нет целых чисел")
		return
	}

	first, last := numbers[0], numbers[len(numbers)-1]
	product := first * last
	

	// Запись результата в файл
	out, err := os.Create(resultPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось создать %s: %v\n", resultPath, err)
		os.Exit(1)
	}

	defer out.Close()

	if _, err := fmt.Fprintf(out, "%d\n", product); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка записи: %v\n", err)
		os.Exit(1)
	}

	// Обязательный вывод на экран по условию!
	fmt.Printf("Проиведение первого (%d) и последнего (%d) чисел: %d\n", first, last, product)
}
