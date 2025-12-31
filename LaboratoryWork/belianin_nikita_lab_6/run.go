package main

import (
	"fmt"
	"strconv"
	"time"
	"belianin_nikita_lab_6/algorithm"
	"belianin_nikita_lab_6/util"
)


// Функция для бенчмарка последовательного вычисления детерминанта
func benchmarkDeterminantSequential(sizes []int) {
	for _, size := range sizes {
		matrix := util.GenerateMatrix(size)

		start := time.Now()
		_ = algorithm.Determinant(matrix)
		elapsed := time.Since(start)


		fmt.Printf("Sequential determinant of matrix %sx%s took %s\n", strconv.Itoa(size), strconv.Itoa(size), elapsed)
	}
}


// Функция для бенчмарка параллельного вычисления детерминанта
func benchmarkDeterminantParallel(sizes []int, threadsList []int) {
	for _, size := range sizes {
		for _, threads := range threadsList {
			matrix := util.GenerateMatrix(size)

			start := time.Now()
			_ = algorithm.DeterminantParallel(matrix, threads)
			eplased := time.Since(start)

			fmt.Printf("Parallel determinant of matrix %sx%s with %d threads took %s\n", strconv.Itoa(size), strconv.Itoa(size), threads, eplased)
		}
	}
}


func benchmarkGaussSequential(sizes []int) {
	for _, size := range sizes {
		matrix := util.GenerateMatrix(size) // свежая матрица

		start := time.Now()
		_ = algorithm.DeterminantGaussSequential(matrix)
		elapsed := time.Since(start)

		fmt.Printf("Sequential (Gauss) %dx%d: %v\n", size, size, elapsed)
	}
}


func benchmarkGaussParallel(sizes []int, threadsList []int) {
	for _, size := range sizes {
		for _, threads := range threadsList {
			matrix := util.GenerateMatrix(size) // свежая матрица для КАЖДОГО прогона

			start := time.Now()
			_ = algorithm.DeterminantGaussParallel(matrix, threads)
			elapsed := time.Since(start)

			fmt.Printf("Parallel (Gauss) %dx%d with %d threads: %v\n", size, size, threads, elapsed)
		}
	}
}


func main() {
	// Список размерностей матриц (снижены размерности из-за долгих вычислений ^_^)
	sizes := []int{7, 8, 9}

	// Список количества потоков для тестирования
	threadsList := []int{2, 4, 6, 8}

	// Запуск бенчмарков
	fmt.Println("Sequential Benchmark:")
	benchmarkDeterminantSequential(sizes)

	fmt.Println("\nParallel Benchmark:")
	benchmarkDeterminantParallel(sizes, threadsList)

	// Список размерностей матриц 
	newsizes := []int{100, 300, 500}
	newthreadsList := []int{2, 4, 6, 8}

	fmt.Println("=== BENCHMARK: GAUSS METHOD ===")
	fmt.Println()

	fmt.Println("SEQUENTIAL:")
	benchmarkGaussSequential(newsizes)

	fmt.Println()
	fmt.Println("PARALLEL:")
	benchmarkGaussParallel(newsizes, newthreadsList)
}
