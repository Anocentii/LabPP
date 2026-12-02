package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	// Подключаемся к TCP-серверу на порт 9090
	conn, err := net.Dial("tcp", "localhost:9090")
	if err != nil {
		log.Fatal("Ошибка подключения: ", err)
	}
	defer conn.Close()

	fmt.Print("Введите сообщение для сервера: ")
	
	// Читаем ввод пользователя с клавиатуры
	reader := bufio.NewReader(os.Stdin)
	msg, _ := reader.ReadString('\n')

	// Отправляем сообщение на сервер
	if _, err := conn.Write([]byte(msg)); err != nil {
		log.Fatal("Ошибка отправки: ", err)
	}

	// Ждем ответ от сервера
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		log.Fatal("Ошибка чтения ответа: ", err)
	}

	// Выводим ответ сервера на экран
	fmt.Printf("Ответ сервера: %s", string(buf[:n]))
}