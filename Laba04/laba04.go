package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)
// Вспомогательные 
var chtenie = bufio.NewReader(os.Stdin)

func prochitatStroku() string {
	vhod, _ := chtenie.ReadString('\n')
	return strings.TrimSpace(vhod)
}

func prochitatCelyeChisla() []int {
	fmt.Print("Введите целые числа через пробел: ")
	polya := strings.Fields(prochitatStroku())
	chisla := make([]int, 0, len(polya))      
	for _, f := range polya {
		chislo, oshibka := strconv.Atoi(f) 
		if oshibka != nil {
			fmt.Printf("Пропущено некорректное значение: %s\n", f)
			continue
		}
		chisla = append(chisla, chislo)
	}
	return chisla
}

// Задание 1

func zadanie1() {
	fmt.Println("=== Задание 1: карта людей ===")
	kartaLyudey := map[string]int{ 
		"Анна":  25,
		"Иван":  30,
		"Мария": 22,
	}

	fmt.Print("Введите имя нового человека: ")
	imyaCheloveka := prochitatStroku() 
	fmt.Print("Введите возраст: ")
	vozrastCheloveka, oshibka := strconv.Atoi(prochitatStroku())
	if oshibka != nil {
		fmt.Println("Некорректный возраст.")
		return
	}
	kartaLyudey[imyaCheloveka] = vozrastCheloveka

	fmt.Println("Все записи:")
	for imya, vozrast := range kartaLyudey { 
		fmt.Printf("%s: %d\n", imya, vozrast)
	}
}

// Задание 2

func sredniyVozrast(kartaLyudey map[string]int) float64 { 
	if len(kartaLyudey) == 0 {
		return 0
	}
	summaVozrastov := 0 
	for _, vozrast := range kartaLyudey {
		summaVozrastov += vozrast
	}
	return float64(summaVozrastov) / float64(len(kartaLyudey))
}

func zadanie2() {
	fmt.Println("=== Задание 2: средний возраст ===")
	kartaLyudey := map[string]int{
		"Анна":  25,
		"Иван":  30,
		"Мария": 22,
	}
	fmt.Printf("Средний возраст: %.2f\n", sredniyVozrast(kartaLyudey))
}

// Задание 3

func zadanie3() {
	fmt.Println("=== Задание 3: удаление по имени ===")
	kartaLyudey := map[string]int{
		"Анна":  25,
		"Иван":  30,
		"Мария": 22,
	}

	fmt.Print("Введите имя для удаления: ")
	imyaDlyaUdaleniya := prochitatStroku()

	if _, suschestvuet := kartaLyudey[imyaDlyaUdaleniya]; suschestvuet { 
		delete(kartaLyudey, imyaDlyaUdaleniya)
		fmt.Printf("Запись '%s' удалена.\n", imyaDlyaUdaleniya)
	} else {
		fmt.Printf("Запись '%s' не найдена.\n", imyaDlyaUdaleniya)
	}

	fmt.Println("Оставшиеся записи:")
	for imya, vozrast := range kartaLyudey {
		fmt.Printf("%s: %d\n", imya, vozrast)
	}
}

// Задание 4

func zadanie4() {
	fmt.Println("=== Задание 4: строка в верхнем регистре ===")
	fmt.Print("Введите строку: ")
	vvedennayaStroka := prochitatStroku() 
	fmt.Println(strings.ToUpper(vvedennayaStroka))
}

// Задание 5

func zadanie5() {
	fmt.Println("=== Задание 5: сумма чисел ===")
	chisla := prochitatCelyeChisla()
	summa := 0 
	for _, chislo := range chisla {
		summa += chislo
	}
	fmt.Printf("Сумма: %d\n", summa)
}

// Задание 6

func zadanie6() {
	fmt.Println("=== Задание 6: массив в обратном порядке ===")
	chisla := prochitatCelyeChisla()
	fmt.Print("В обратном порядке: ")
	for i := len(chisla) - 1; i >= 0; i-- {
		fmt.Printf("%d ", chisla[i])
	}
	fmt.Println()
}

func main() {
	zadaniya := map[string]func(){ 
		"1": zadanie1,
		"2": zadanie2,
		"3": zadanie3,
		"4": zadanie4,
		"5": zadanie5,
		"6": zadanie6,
	}

	for {
		fmt.Println("\nВыберите задание (1-6) или 0 для выхода:")
		vybor := prochitatStroku() 
		if vybor == "0" {
			fmt.Println("Выход.")
			return
		}
		if funkciya, est := zadaniya[vybor]; est { 
			funkciya()
		} else {
			fmt.Println("Неверный выбор.")
		}
	}
}
