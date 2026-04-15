package internal

import "errors"

// IsEven перевіряє число на парність
func IsEven(n int) bool {
	return n%2 == 0
}

// SafeDivide виконує ділення та повертає помилку при діленні на нуль
func SafeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}
