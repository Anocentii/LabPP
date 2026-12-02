package main

import (
	"fmt"
	"math/rand"
	"time"
)

func generatorChisel(kanal chan<- int) {
	for i := 0; i < 10; i++ {
		time.Sleep(200 * time.Millisecond)
		kanal <- rand.Intn(100)
	}
	close(kanal)
}

func opredelitelChetnosti(vhod <-chan int, vyhod chan<- string) {
	for chislo := range vhod {
		if chislo%2 == 0 {
			vyhod <- fmt.Sprintf("%d — чётное", chislo)
		} else {
			vyhod <- fmt.Sprintf("%d — нечётное", chislo)
		}
	}
	close(vyhod)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	kanalChisel := make(chan int)
	kanalChetnosti := make(chan string)

	go generatorChisel(kanalChisel)
	go opredelitelChetnosti(kanalChisel, kanalChetnosti)

	// select прием из нескол. чисел и обработка первого готового
	for {
		select {
		case soobshenie, ok := <-kanalChetnosti:
			if !ok {
				fmt.Println("Все каналы закрыты, выходим")
				return
			}
			fmt.Println("Результат:", soobshenie)
		case <-time.After(1 * time.Second):
			fmt.Println("Таймаут — данных нет")
			return
		}
	}
}