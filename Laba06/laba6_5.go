package main

import (
	"fmt"
	"sync"
)

type Zapros struct {
	A     float64
	B     float64
	Op    string // +, -, /, *
	Otv   chan float64
	Oshib chan error
}

// Чтение и обработка запросов в определенную горутину
func serverKalkulyatora(zaprosy <-chan Zapros, wg *sync.WaitGroup) {
	defer wg.Done()
	for zapros := range zaprosy {
		go func(z Zapros) { // каждая операция это своя горутина
			switch z.Op {
			case "+":
				z.Otv <- z.A + z.B
			case "-":
				z.Otv <- z.A - z.B
			case "*":
				z.Otv <- z.A * z.B
			case "/":
				if z.B == 0 {
					z.Oshib <- fmt.Errorf("деление на ноль")
					return
				}
				z.Otv <- z.A / z.B
			default:
				z.Oshib <- fmt.Errorf("неизвестная операция: %s", z.Op)
			}
		}(zapros)
	}
}

func main() {
	zaprosy := make(chan Zapros)
	var wg sync.WaitGroup
	wg.Add(1)
	go serverKalkulyatora(zaprosy, &wg)

	// Клиентские запросы
	operacii := []struct {
		A, B float64
		Op   string
	}{
		{10, 5, "+"},
		{10, 5, "-"},
		{10, 5, "*"},
		{10, 5, "/"},
		{7, 0, "/"},
		{3, 4, "^"},
	}

	var klientWG sync.WaitGroup
	for _, op := range operacii {
		klientWG.Add(1)
		go func(a, b float64, op string) {
			defer klientWG.Done()
			otv := make(chan float64, 1)
			oshibka := make(chan error, 1)
			zaprosy <- Zapros{A: a, B: b, Op: op, Otv: otv, Oshib: oshibka}

			select {
			case r := <-otv:
				fmt.Printf("%.2f %s %.2f = %.2f\n", a, op, b, r)
			case e := <-oshibka:
				fmt.Printf("%.2f %s %.2f — ошибка: %v\n", a, op, b, e)
			}
		}(op.A, op.B, op.Op)
	}

	klientWG.Wait()
	close(zaprosy)
	wg.Wait()
	fmt.Println("Калькулятор завершён")
}