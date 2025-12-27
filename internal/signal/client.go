package signal

import (
	"log"

	"github.com/gorilla/websocket"
)

type Client struct {
	Id                 string
	userName           string
	RoomId             string
	Send               chan []byte
	Video              bool // 是否传输视频
	Audio              bool // 是否传输音频
	Conn               *websocket.Conn
	EnableConversation bool // 是否开启语音
	// mutex    sync.Mutex // 并发访问互斥锁
}

func (c *Client) writePump() {

	for message := range c.Send {
		w, err := c.Conn.NextWriter(websocket.TextMessage)
		if err != nil {
			return
		}
		log.Println("Sending message to client:", string(message))
		w.Write(message)
		if err := w.Close(); err != nil {
			return
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		hub := GetHub()
		hub.Unregister <- c
		close(c.Send)
		c.Conn.Close()
	}()
	log.Println("Client read pump started:", c.Id)
	hub := GetHub()
	for {
		messageType, message, err := c.Conn.ReadMessage()
		if err != nil {
			log.Println("Failed to read message:", err)
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		log.Printf("Receive message type: %d, message: %s", messageType, string(message))
		hub.handleMessage(c, message)
	}
}
