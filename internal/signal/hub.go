package signal

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/OmnistormX/golang-backend-template/internal/service/auth"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	WAIT_TIMEOUT = 5 * time.Second
)

// 信令中心
type Hub struct {
	Clients map[string]*Client // 连接池

	Register   chan *Client // 连接通道
	Unregister chan *Client // 断开连接通道
	broadcast  chan Message

	mutex sync.RWMutex
}

var hubInstance *Hub
var once sync.Once

func GetHub() *Hub {
	once.Do(func() {
		hubInstance = &Hub{
			Clients:    make(map[string]*Client),
			Register:   make(chan *Client),
			broadcast:  make(chan Message),
			Unregister: make(chan *Client),
		}
		go hubInstance.run()
	})
	return hubInstance
}

// 允许跨域连接
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.Register:
			h.registerClient(client)
		case client := <-h.Unregister:
			h.UnregisterClient(client)
		case msg := <-h.broadcast:
			h.broadcastMessage(msg)
		}
	}
}

func (h *Hub) broadcastMessage(msg Message) {
	// h.mutex.RLock()
	// defer h.mutex.RUnlock()
	// roomId := msg.Data["roomId"].(string)
	// msgBytes, _ := json.Marshal(msg)
	// for _, client := range h.Rooms[roomId].Clients {
	// 	select {
	// 	case client.Send <- msgBytes:
	// 	default:
	// 		h.UnregisterClient(client)
	// 	}
	// }
}

func (h *Hub) handleUpdateRoomMembers(client *Client, msg Message) {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
}

func (h *Hub) handleCreateRoom(client *Client, msg Message) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

}

func (h *Hub) handleUserLeft(client *Client, message Message) {
}

// client 加入房间
func (h *Hub) handleJoinRoom(client *Client, message Message) {
}

// 向房间管理者发送请求
func (h *Hub) admitMember(client *Client, message Message) {

}

// message.Data:
//
//	{
//		"roomId": roomId,
//		"userId": userId,
//	}
func (h *Hub) handleAdmitMember(client *Client, message Message) {
}

func HandleWebSocket(c *gin.Context) {
	token := c.Query("token")
	userId := c.Query("userId")
	roomId := c.Query("roomId")
	userName := c.Query("userName")

	log.Println("token:", token)
	// token 校验
	if claims, err := auth.ParseAndValidateToken(token); err != nil {
		log.Println("Failed to validate token:", err)
		return
	} else if claims.UserId != userId {
		log.Println("claims:", claims.UserId)
		log.Println("Token userId not match")
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("Failed to upgrade connection:", err)
		return
	}

	log.Println("Client connected:", userId)

	client := &Client{
		Id:                 userId,
		userName:           userName,
		Conn:               conn,
		RoomId:             roomId,
		Send:               make(chan []byte, 256),
		EnableConversation: true,
	}

	// 注册到 Hub（Hub负责创建SFU Peer）
	hub := GetHub()
	hub.Register <- client

	go client.writePump()
	go client.readPump()
}

func (h *Hub) error(client *Client, err string) {
	errMsg := Message{
		Type: TypeError,
		Data: map[string]any{
			"error": err,
		},
	}
	errBytes, _ := json.Marshal(errMsg)
	select {
	case client.Send <- errBytes:
	case <-time.After(WAIT_TIMEOUT):
		log.Printf("Failed to send error message to client %s", client.Id)
		h.Unregister <- client
	}
}
