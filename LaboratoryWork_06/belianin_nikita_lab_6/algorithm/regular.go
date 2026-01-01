package algorithm

import (
	"math"
	"belianin_nikita_lab_6/util"
)


// Функция для вычисления детерминанта матрицы
func Determinant(matrix [][]float64) float64 {
	size := len(matrix)

	if size == 1 {
		return matrix[0][0]
	}

	if size == 2 {
		return matrix[0][0]*matrix[1][1] - matrix[0][1]*matrix[1][0]
	}

	// Рекурсивное вычисление детерминанта по разложению по первой строке
	determinant := 0.0
	for j := 0; j < size; j++ {
		subMatrix := util.GetMinor(matrix, j)
		sign :=1

		if j%2 != 0 {
			sign = -1
		}

		determinant += float64(sign) * matrix[0][j] * Determinant(subMatrix)
	}

	return determinant
}


// DeterminantGaussSequential — последовательная реализация метода Гаусса
func DeterminantGaussSequential(matrix [][]float64) float64 {
	n := len(matrix)
	if n == 0 {
		return 1.0
	}

	// Копируем матрицу
	a := make([][]float64, n)
	for i := range a {
		a[i] = make([]float64, n)
		copy(a[i], matrix[i])
	}

	det := 1.0

	for i := 0; i < n; i++ {
		// Частичный pivoting: находим строку с макс. элементом в столбце i
		maxRow := i
		for k := i + 1; k < n; k++ {
			if math.Abs(a[k][i]) > math.Abs(a[maxRow][i]) {
				maxRow = k
			}
		}

		// Если столбец нулевой — определитель = 0
		if math.Abs(a[maxRow][i]) < 1e-12 {
			return 0.0
		}

		// Меняем строки, если нужно
		if maxRow != i {
			a[i], a[maxRow] = a[maxRow], a[i]
			det *= -1
		}

		det *= a[i][i]

		// Прямой ход: обнуляем элементы под диагональю
		for k := i + 1; k < n; k++ {
			factor := a[k][i] / a[i][i]
			for j := i; j < n; j++ {
				a[k][j] -= factor * a[i][j]
			}
		}
	}

	return det
}