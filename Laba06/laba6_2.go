package main

import "fmt"

// генератор чисел Фибоначчи в канал
func generatorFibonacci(kolichestvo int, kanal chan<- int) {
	a, b := 0, 1
	for i := 0; i < kolichestvo; i++ {
		kanal <- a
		a, b = b, a+b
	}
	close(kanal) // нет данных, без продолжение невозможно
}

// чтение канала до закрытия
func chitatel(kanal <-chan int) {
	for chislo := range kanal {
		fmt.Println("Получено:", chislo)
	}
	fmt.Println("Канал закрыт, чтение завершено")
}

func main() {
	kanal := make(chan int)

	go generatorFibonacci(10, kanal)
	chitatel(kanal) // главный канал
}
