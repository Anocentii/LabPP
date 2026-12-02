package main

import (
	"fmt"
	"sync"
)

var schetchik int // общий счётчик

// Версия без мьютекса
func uvelichivatBezMu(kolichestvo int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < kolichestvo; i++ {
		schetchik++ // гонка данных
	}
}

// Версия с мьютексом
func uvelichivatSMu(mu *sync.Mutex, kolichestvo int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < kolichestvo; i++ {
		mu.Lock()
		schetchik++
		mu.Unlock()
	}
}

func main() {
	// Без мьютекса 
	schetchik = 0
	var wg1 sync.WaitGroup
	const gorutin = 10
	const iteraciy = 10000
	wg1.Add(gorutin)
	for i := 0; i < gorutin; i++ {
		go uvelichivatBezMu(iteraciy, &wg1)
	}
	wg1.Wait()
	fmt.Println("Без мьютекса итог:", schetchik, "(ожидалось", gorutin*iteraciy, ")")

	// С мьютексом
	schetchik = 0
	var wg2 sync.WaitGroup
	var mu sync.Mutex
	wg2.Add(gorutin)
	for i := 0; i < gorutin; i++ {
		go uvelichivatSMu(&mu, iteraciy, &wg2)
	}
	wg2.Wait()
	fmt.Println("С мьютексом итог:  ", schetchik, "(ожидалось", gorutin*iteraciy, ")")
}