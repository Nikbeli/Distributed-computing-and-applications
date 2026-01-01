package algorithm

import (
	"sync"
	"math"
	"belianin_nikita_lab_6/util"
)


func DeterminantParallel(matrix [][]float64, workers int) float64 {
	size := len(matrix)

	if size == 1 {
		return matrix[0][0]
	}

	if size == 2 {
		return matrix[0][0]*matrix[1][1] - matrix[0][1]*matrix[1][0]
	}

	determinant := 0.0
	waitGroup := sync.WaitGroup{}
	mutex := sync.Mutex{}
	chunks := size / workers

	if chunks == 0 {
		chunks = 1
	}

	for j := 0; j < size; j += chunks {
		waitGroup.Add(1)

		go func(jStart int) {
			defer waitGroup.Done()
			localDeterminant := 0.0
			for jj := jStart; jj < jStart + chunks && jj < size; jj++ {
				subMatrix := util.GetMinor(matrix, jj)
				sign := 1

				if jj%2 != 0 {
					sign = -1
				}

				localDeterminant += float64(sign) * matrix[0][jj] * DeterminantParallel(subMatrix, workers)
			}

			mutex.Lock()
			determinant += localDeterminant
			mutex.Unlock()
		}(j)
	}

	waitGroup.Wait()
	return determinant
}


// DeterminantGaussParallel — параллельная реализация метода Гаусса
func DeterminantGaussParallel(matrix [][]float64, numWorkers int) float64 {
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
		// Pivoting — делаем последовательно (его сложно распараллелить)
		maxRow := i
		for k := i + 1; k < n; k++ {
			if math.Abs(a[k][i]) > math.Abs(a[maxRow][i]) {
				maxRow = k
			}
		}

		if math.Abs(a[maxRow][i]) < 1e-12 {
			return 0.0
		}

		if maxRow != i {
			a[i], a[maxRow] = a[maxRow], a[i]
			det *= -1
		}

		det *= a[i][i]

		// Параллелизм: обрабатываем строки [i+1, n) параллельно
		var wg sync.WaitGroup
		rowsToProcess := n - i - 1
		if rowsToProcess <= 0 {
			continue
		}

		rowsPerWorker := (rowsToProcess + numWorkers - 1) / numWorkers // округление вверх

		for w := 0; w < numWorkers; w++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				startRow := i + 1 + workerID*rowsPerWorker
				endRow := startRow + rowsPerWorker
				if endRow > n {
					endRow = n
				}

				for k := startRow; k < endRow; k++ {
					factor := a[k][i] / a[i][i]
					for j := i; j < n; j++ {
						a[k][j] -= factor * a[i][j]
					}
				}
			}(w)
		}
		wg.Wait()
	}

	return det
}