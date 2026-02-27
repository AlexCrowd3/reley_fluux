package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Структура события Nostr (NIP-01)
type Event struct {
	ID        string     `json:"id"`
	PubKey    string     `json:"pubkey"`
	CreatedAt int64      `json:"created_at"`
	Kind      int        `json:"kind"`
	Tags      [][]string `json:"tags"`
	Content   string     `json:"content"`
	Sig       string     `json:"sig"`
}

// Client хранит соединение и его активную подписку
type Client struct {
	conn  *websocket.Conn
	subID string
}

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	// Список всех подключенных клиентов
	clients = make(map[*Client]bool)
	mu      sync.Mutex
)

func main() {
	http.HandleFunc("/", handleConnections)
	port := "8080"
	fmt.Printf("MVP Relay запущен на порту %s. Режим: In-Memory ретранслятор.\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Ошибка апгрейда: %v", err)
		return
	}
	client := &Client{conn: ws}
	
	mu.Lock()
	clients[client] = true
	mu.Unlock()

	defer func() {
		mu.Lock()
		delete(clients, client)
		mu.Unlock()
		ws.Close()
	}()

	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			break
		}

		var raw []json.RawMessage
		if err := json.Unmarshal(msg, &raw); err != nil {
			continue
		}

		typeStr := string(raw[0])
		switch typeStr {
		case `"EVENT"`:
			var ev Event
			json.Unmarshal(raw[1], &ev)
			// Сразу транслируем событие другим
			broadcast(ev)
			// Отвечаем OK (согласно протоколу Nostr)
			ws.WriteJSON([]interface{}{"OK", ev.ID, true, ""})

		case `"REQ"`:
			var subID string
			json.Unmarshal(raw[1], &subID)
			client.subID = subID
			// Отправляем EOSE (конец очереди), так как мы не храним историю долго
			ws.WriteJSON([]interface{}{"EOSE", subID})
		}
	}
}

func broadcast(ev Event) {
	mu.Lock()
	defer mu.Unlock()

	// Ищем целевой pubkey в тегах ["p", "pubkey"]
	var targetPubkey string
	for _, tag := range ev.Tags {
		if len(tag) >= 2 && tag[0] == "p" {
			targetPubkey = tag[1]
		}
	}

	payload, _ := json.Marshal([]interface{}{"EVENT", "", ev})

	for client := range clients {
		// В MVP просто шлем всем активным подписчикам
		// (В будущем здесь можно фильтровать по client.subID)
		var msg []interface{}
		json.Unmarshal(payload, &msg)
		msg[1] = client.subID // Подменяем ID подписки для каждого клиента
		client.conn.WriteJSON(msg)
	}
}