package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Функция 1: расчёт факториала
func faktorial(chislo int, wg *sync.WaitGroup) {
	defer wg.Done()
	rezultat := 1 // возврат 1
	for i := 2; i <= chislo; i++ {
		time.Sleep(50 * time.Millisecond) // имитация задержки
		rezultat *= i
	}
	fmt.Printf("[Факториал] %d! = %d\n", chislo, rezultat)
}

// Функция 2: генерация случайных чисел
func sluchaynyeChisla(kolichestvo int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < kolichestvo; i++ {
		time.Sleep(70 * time.Millisecond)
		fmt.Printf("[Случайное] %d\n", rand.Intn(100)) // вызов math
	}
}

// Функция 3: сумма числового ряда 1 + 1/2 + 1/3...
func summaRyada(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	summa := 0.0
	for i := 1; i <= n; i++ {
		time.Sleep(60 * time.Millisecond)
		summa += 1.0 / float64(i) // преобр. переменной
	}
	fmt.Printf("[Сумма ряда] H(%d) = %.4f\n", n, summa)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	var wg sync.WaitGroup // завершение горутин ожидание
	wg.Add(3)

	start := time.Now()

	// запуск трех горутин однов.
	go faktorial(10, &wg)
	go sluchaynyeChisla(5, &wg)
	go summaRyada(10, &wg)

	wg.Wait()
	fmt.Printf("\nВсе горутины завершены за %v\n", time.Since(start))
}
