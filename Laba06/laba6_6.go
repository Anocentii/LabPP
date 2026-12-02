package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

func reverseString(s string) string { // переворот строки с учетом руны
	runy := []rune(s)
	for i, j := 0, len(runy)-1; i < j; i, j = i+1, j-1 {
		runy[i], runy[j] = runy[j], runy[i]
	}
	return string(runy)
}

// Воркер, чтение задач и запись в результат
func worker(id int, zadachi <-chan string, rezultaty chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for stroka := range zadachi {
		perevernutaya := reverseString(stroka)
		rezultaty <- fmt.Sprintf("[воркер %d] %q -> %q", id, stroka, perevernutaya)
	}
}

func main() {
	// Первич. данные
	strokiVhod := []string{
		"привет", "мир", "golang", "горутина", "канал",
		"мьютекс", "воркер", "пул", "select", "фибоначчи",
	}

	// Количество воркеров
	var kolichestvoWorkerov int
	fmt.Print("Введите количество воркеров: ")
	fmt.Scan(&kolichestvoWorkerov)
	if kolichestvoWorkerov <= 0 {
		kolichestvoWorkerov = 1
	}

	zadachi := make(chan string, len(strokiVhod))
	rezultaty := make(chan string, len(strokiVhod))

	for _, s := range strokiVhod { // Очередь задач
		zadachi <- s
	}
	close(zadachi)

	// Запуск пул воркеров
	var wg sync.WaitGroup
	for i := 1; i <= kolichestvoWorkerov; i++ {
		wg.Add(1)
		go worker(i, zadachi, rezultaty, &wg)
	}

	// Закрытие каналов результатов
	go func() {
		wg.Wait()
		close(rezultaty)
	}()

	// Сбор результатов
	var vseRezultaty []string
	for r := range rezultaty {
		fmt.Println(r)
		vseRezultaty = append(vseRezultaty, r)
	}

	// Запись в файл
	fayl, err := os.Create("rezultaty.txt")
	if err != nil {
		fmt.Println("Ошибка создания файла:", err)
		return
	}
	defer fayl.Close()

	writer := bufio.NewWriter(fayl)
	for _, r := range vseRezultaty {
		writer.WriteString(r + "\n")
	}
	writer.Flush()
	fmt.Println("\nРезультаты записаны в rezultaty.txt")

	// Вывод содерж. файла обратно
	fmt.Println("\n--- содержимое файла ---")
	content, _ := os.ReadFile("rezultaty.txt")
	fmt.Println(strings.TrimSpace(string(content)))
}