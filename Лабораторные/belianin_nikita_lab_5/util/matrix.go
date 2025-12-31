package util

import (
	"math/rand"
)


// Функция создания квадратной матрицы заданного размера
func CreateMatrix(size int) [][]int {
	matrix := make([][]int, size)

	for i := range matrix {
		matrix[i] = make([]int, size)
		for j := range matrix[i] {
			// Заполним случайными числами от 0 до 25
			matrix[i][j] = rand.Intn(25)
		}
	}

	returun matrix
}