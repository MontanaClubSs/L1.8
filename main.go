package main

import "fmt"

// создадим функцию которая устанавливает i-й бит числа num в значение val
func bit(num int64, u uint, val int) int64 {

	// для перевода нумерации с 1 в 0, вычитаем 1
	shift := u - 1

	// создаем переменную для привидения к int64
	mask := int64(1 << shift)

	// производим условную проверку
	if val == 1 {
		// с помощью | - (или) устанавливаем бит в 1
		return num | mask
	} else {
		// или очищаем бит с помощью оператора &^ (устанвливаем 0)
		return num &^ mask
	}
}

func main() {
	var currentVal int64 = 5 // переводим в двоичное

	// производим вывод
	fmt.Println("Исходное число:", currentVal)
	fmt.Printf("Двоичное: %04b\n", currentVal)

	// преобразуем целое число в uint
	position := uint(1)
	targetValue := 0

	result := bit(currentVal, position, targetValue)

	fmt.Println("")
	fmt.Println("Новое число:", result)
	fmt.Printf("Двоичное: %04b\n", result)

	// устанавливаем тот же бит обратно в 1
	resultBack := bit(result, position, 1)

	fmt.Println("")
	fmt.Println("Откат")
	fmt.Println("Число:", resultBack)
	fmt.Printf("Двоичное представление: %04b\n", resultBack)
}
