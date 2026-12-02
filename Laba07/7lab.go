// main.go
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// 1-3. TCP Сервер и клиент

func ObrabotatTCPSoedinenie(soedinenie net.Conn, gruppa *sync.WaitGroup, kanalOstanovki <-chan struct{}) {
	defer gruppa.Done()
	defer soedinenie.Close()

	chitatel := bufio.NewReader(soedinenie)
	for {
		select {
		case <-kanalOstanovki:
			soedinenie.Write([]byte("Сервер завершает работу\n"))
			return
		default:
		}

		soedinenie.SetReadDeadline(time.Now().Add(30 * time.Second))
		soobshchenie, oshibka := chitatel.ReadString('\n')
		if oshibka != nil {
			return
		}

		if len(soobshchenie) > 0 && soobshchenie[len(soobshchenie)-1] == '\n' {
			soobshchenie = soobshchenie[:len(soobshchenie)-1]
		}
		fmt.Printf("[TCP] Получено сообщение: %s\n", soobshchenie)

		podtverzhdenie := fmt.Sprintf("Сообщение получено: %s\n", soobshchenie)
		if _, oshibka := soedinenie.Write([]byte(podtverzhdenie)); oshibka != nil {
			log.Println("Ошибка отправки подтверждения:", oshibka)
			return
		}
	}
}

func ZapustitTCPServer(adres string, kanalOstanovki <-chan struct{}) (net.Listener, *sync.WaitGroup) {
	slushatel, oshibka := net.Listen("tcp", adres)
	if oshibka != nil {
		log.Fatal("Ошибка запуска TCP-сервера:", oshibka)
	}

	var gruppa sync.WaitGroup
	fmt.Println("[TCP] Сервер запущен на", adres)

	go func() {
		for {
			soedinenie, oshibka := slushatel.Accept()
			if oshibka != nil {
				select {
				case <-kanalOstanovki:
					return
				default:
					log.Println("Ошибка принятия соединения:", oshibka)
					continue
				}
			}

			gruppa.Add(1)
			go ObrabotatTCPSoedinenie(soedinenie, &gruppa, kanalOstanovki)
		}
	}()

	return slushatel, &gruppa
}

func ZapustitTCPKlient(adres, soobshchenie string) {
	soedinenie, oshibka := net.Dial("tcp", adres)
	if oshibka != nil {
		log.Println("Ошибка подключения клиента:", oshibka)
		return
	}
	defer soedinenie.Close()

	_, oshibka = soedinenie.Write([]byte(soobshchenie + "\n"))
	if oshibka != nil {
		log.Println("Ошибка отправки:", oshibka)
		return
	}

	chitatel := bufio.NewReader(soedinenie)
	otvet, oshibka := chitatel.ReadString('\n')
	if oshibka != nil {
		log.Println("Ошибка чтения ответа:", oshibka)
		return
	}

	fmt.Printf("[Клиент] Ответ от сервера: %s", otvet)
}

// 4-5. HTTP Сервер

func MiddlewareLogirovaniya(sleduyushchiy http.Handler) http.Handler {
	return http.HandlerFunc(func(pisatel http.ResponseWriter, zapros *http.Request) {
		nachalo := time.Now()
		sleduyushchiy.ServeHTTP(pisatel, zapros)
		dlitelnost := time.Since(nachalo)
		log.Printf("[HTTP] %s %s выполнено за %s", zapros.Method, zapros.URL.Path, dlitelnost)
	})
}

func ObrabotchikPrivet(pisatel http.ResponseWriter, zapros *http.Request) {
	if zapros.Method != http.MethodGet {
		http.Error(pisatel, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(pisatel, "Привет, мир!")
}

func ObrabotchikDannyh(pisatel http.ResponseWriter, zapros *http.Request) {
	if zapros.Method != http.MethodPost {
		http.Error(pisatel, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var dannye map[string]interface{}
	if oshibka := json.NewDecoder(zapros.Body).Decode(&dannye); oshibka != nil {
		http.Error(pisatel, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("[HTTP POST /data] Получены данные:")
	json.NewEncoder(os.Stdout).Encode(dannye)

	pisatel.WriteHeader(http.StatusOK)
	fmt.Fprintln(pisatel, "Данные получены")
}

func ObrabotchikOProekte(pisatel http.ResponseWriter, zapros *http.Request) {
	fmt.Fprintln(pisatel, "Это лабораторная работа №7")
}

// 6. WebSocket Чат

var usovershenstvovatel = websocket.Upgrader{
	CheckOrigin: func(zapros *http.Request) bool { return true },
}

type Chat struct {
	klienty map[*websocket.Conn]bool
	mutex   sync.RWMutex
}

func NovyiChat() *Chat {
	return &Chat{klienty: make(map[*websocket.Conn]bool)}
}

func (chat *Chat) Dobavit(soedinenie *websocket.Conn) {
	chat.mutex.Lock()
	defer chat.mutex.Unlock()
	chat.klienty[soedinenie] = true
}

func (chat *Chat) Udalit(soedinenie *websocket.Conn) {
	chat.mutex.Lock()
	defer chat.mutex.Unlock()
	delete(chat.klienty, soedinenie)
}

func (chat *Chat) Rassylat(soobshchenie []byte) {
	chat.mutex.RLock()
	defer chat.mutex.RUnlock()
	for klient := range chat.klienty {
		if oshibka := klient.WriteMessage(websocket.TextMessage, soobshchenie); oshibka != nil {
			klient.Close()
			delete(chat.klienty, klient)
		}
	}
}

// const ws = new WebSocket('ws://localhost:8080/ws');
// ws.onmessage = e => console.log('Получено:', e.data);
// ws.onopen = () => ws.send('Привет из браузера!');

func (chat *Chat) ObrabotatWS(pisatel http.ResponseWriter, zapros *http.Request) {
	soedinenie, oshibka := usovershenstvovatel.Upgrade(pisatel, zapros, nil)
	if oshibka != nil {
		log.Println("WebSocket upgrade ошибка:", oshibka)
		return
	}

	chat.Dobavit(soedinenie)
	defer func() {
		chat.Udalit(soedinenie)
		soedinenie.Close()
	}()

	for {
		tipSoobshcheniya, soobshchenie, oshibka := soedinenie.ReadMessage()
		if oshibka != nil {
			break
		}
		log.Printf("[WS] Сообщение: %s", soobshchenie)
		chat.Rassylat(append([]byte("Клиент: "), soobshchenie...))
		_ = tipSoobshcheniya
	}
}

// main

func main() {
	kanalOstanovki := make(chan struct{})
	var gruppaTCP sync.WaitGroup

	tcpAdres := "localhost:9090"
	slushatel, gruppa := ZapustitTCPServer(tcpAdres, kanalOstanovki)
	gruppaTCP = *gruppa

	go func() {
		time.Sleep(1 * time.Second)
		ZapustitTCPKlient(tcpAdres, "Тестовое сообщение от клиента")
	}()

	router := http.NewServeMux()
	router.HandleFunc("/hello", ObrabotchikPrivet)
	router.HandleFunc("/data", ObrabotchikDannyh)
	router.HandleFunc("/about", ObrabotchikOProekte)

	chat := NovyiChat()
	router.HandleFunc("/ws", chat.ObrabotatWS)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: MiddlewareLogirovaniya(router),
	}

	go func() {
		fmt.Println("[HTTP] Сервер запущен на :8080")
		if oshibka := httpServer.ListenAndServe(); oshibka != nil && oshibka != http.ErrServerClosed {
			log.Fatal("HTTP сервер:", oshibka)
		}
	}()

	kanalSignalov := make(chan os.Signal, 1)
	signal.Notify(kanalSignalov, os.Interrupt, syscall.SIGTERM)
	<-kanalSignalov
	fmt.Println("\nПолучен сигнал остановки, завершаем работу...")

	close(kanalOstanovki)
	slushatel.Close()
	gruppaTCP.Wait()

	kontekst, otmena := context.WithTimeout(context.Background(), 5*time.Second)
	defer otmena()
	if oshibka := httpServer.Shutdown(kontekst); oshibka != nil {
		log.Println("Ошибка остановки HTTP сервера:", oshibka)
	}

	fmt.Println("Сервер остановлен.")
}