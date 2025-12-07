package main

import "fmt"

func main() {
	var choice int

	for {
		fmt.Println("1. Сложить 2 матрицы")
		fmt.Println("2. Умножить матрицу на число")
		fmt.Println("3. Умножить матрицы")
		fmt.Println("4. Выйти")
		fmt.Print("Что бы продолжить, выберите действие: ")
		fmt.Scan(&choice)

		if choice == 4 {
			fmt.Println("Выход.")
			break
		}

		if choice < 1 || choice > 3 {
			fmt.Println("Неверное значение. Попробуйте снова.")
			fmt.Println()
			continue
		}

		var size int
        fmt.Println("Выберите размерность матрицы: ")
        fmt.Println("1. 2х2")
        fmt.Println("2. 3x3")
        fmt.Print("Выбор: ")
		fmt.Scan(&size)

		if size != 1 && size != 2 {
			fmt.Println("Поддерживаются только размеры 2х2 и 3х3.")
			fmt.Println()
			continue
		}

		switch choice {
		case 1: // Сложение
			if size == 1 { // size == 1 (2x2)
				var A, B, C [2][2]int
				fmt.Println("Введите первую матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&A[i][j])
					}
				}
				fmt.Println("Введите вторую матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&B[i][j])
					}
				}
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						C[i][j] = A[i][j] + B[i][j]
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Print(C[i][j], " ")
					}
					fmt.Println()
				}
			} else { // size == 2(3x3)
				var A, B, C [3][3]int
				fmt.Println("Введите первую матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&A[i][j])
					}
				}
				fmt.Println("Введите вторую матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&B[i][j])
					}
				}
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						C[i][j] = A[i][j] + B[i][j]
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Print(C[i][j], " ")
					}
					fmt.Println()
				}
			}

		case 2: // Умножение на число
			var scalar int
			if size == 1 { // size == 1 (2x2)
				var matrix [2][2]int
				fmt.Println("Введите матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&matrix[i][j])
					}
				}
				fmt.Print("Введите число, на которое нужно умножить: ")
				fmt.Scan(&scalar)
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						matrix[i][j] *= scalar
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Print(matrix[i][j], " ")
					}
					fmt.Println()
				}
			} else { // size == 2(3x3)
				var matrix [3][3]int
				fmt.Println("Введите матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&matrix[i][j])
					}
				}
				fmt.Print("Введите число: ")
				fmt.Scan(&scalar)
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						matrix[i][j] *= scalar
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Print(matrix[i][j], " ")
					}
					fmt.Println()
				}
			}

		case 3: // Умножение матриц
			if size == 1 { // size == 1 (2x2)
				var A, B, C [2][2]int
				fmt.Println("Введите первую матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&A[i][j])
					}
				}
				fmt.Println("Введите вторую матрицу:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Scan(&B[i][j])
					}
				}
				// C = A * B
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						C[i][j] = A[i][0]*B[0][j] + A[i][1]*B[1][j]
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 2; i++ {
					for j := 0; j < 2; j++ {
						fmt.Print(C[i][j], " ")
					}
					fmt.Println()
				}
			} else { // size == 2 (3x3)
				var A, B, C [3][3]int
				fmt.Println("Введите первую матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&A[i][j])
					}
				}
				fmt.Println("Введите вторую матрицу:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Scan(&B[i][j])
					}
				}
				// C = A * B
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						C[i][j] = 0
						for k := 0; k < 3; k++ {
							C[i][j] += A[i][k] * B[k][j]
						}
					}
				}
				fmt.Println("Результат:")
				for i := 0; i < 3; i++ {
					for j := 0; j < 3; j++ {
						fmt.Print(C[i][j], " ")
					}
					fmt.Println()
				}
			}
		}

		fmt.Println() // пустая строка для улучшения читаемости
	}
}