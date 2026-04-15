package main

import (
	"fmt"
	"log"

	// Увага: переконайтеся, що шлях збігається з назвою вашого модуля в go.mod
	"github.com/Mini-max-Maxi-min/lab1-tooling/internal"
)

func main() {
	fmt.Println("=== Лабораторна робота №1: Налаштування інструментарію Go ===")
	fmt.Println("Розробник: Mini-max-Maxi-min")
	fmt.Println("------------------------------------------------------------")

	// 1. Приклад роботи з функцією IsEven
	number := 42
	if internal.IsEven(number) {
		fmt.Printf("Число %d є парним\n", number)
	} else {
		fmt.Printf("Число %d є непарним\n", number)
	}

	// 2. Приклад роботи з SafeDivide (з правильною обробкою помилки)
	// Тепер лінтер (errcheck) буде задоволений, бо ми перевіряємо 'err'
	a, b := 10.0, 0.0
	result, err := internal.SafeDivide(a, b)
	if err != nil {
		// Виводимо повідомлення про помилку, якщо дільник — нуль
		fmt.Printf("Помилка при діленні %.2f на %.2f: %v\n", a, b, err)
	} else {
		fmt.Printf("Результат ділення %.2f на %.2f = %.2f\n", a, b, result)
	}

	// 3. Ще один виклик для перевірки успішного результату
	resOk, errOk := internal.SafeDivide(10, 2)
	if errOk != nil {
		log.Printf("Непередбачувана помилка: %v", errOk)
	} else {
		fmt.Printf("Успішне ділення: 10 / 2 = %.2f\n", resOk)
	}

	fmt.Println("------------------------------------------------------------")
	fmt.Println("Програма завершила роботу успішно.")
}
