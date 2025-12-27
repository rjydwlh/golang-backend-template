package signal

import (
	"encoding/json"
	"log"
)

const (
	// 消息类型
	TypeJoinRoom            = "join-room"
	TypeOffer               = "offer"
	TypeAnswer              = "answer"
	TypeCandidate           = "candidate"
	TypeLeaveRoom           = "leave-room"
	TypeCreateRoom          = "create-room"
	TypeUpdateRoomMembers   = "update-room-members"
	TypeAdmitMember         = "admit-member"
	TypeError               = "error"
	TypeUpdatePublishStatus = "update-publish-status"
	TypeCloseRoom           = "close-room"

	TypeMuteAll = "mute-all"
	TypeChat    = "chat"

	TypeKickOff     = "kick-off"
	TypeControlChat = "control-chat"
)

// 处理 ws 的各种 message
func (h *Hub) handleMessage(client *Client, message []byte) {
	var msg Message
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Println("Failed to parse message:", err)
		return
	}
	log.Println("Received message:", msg.Type)
	switch msg.Type {

	default:
		log.Printf("Unknown message type: %s", msg.Type)
		h.error(client, "Unknown message type")
	}
}
