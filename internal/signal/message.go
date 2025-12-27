package signal

type Message struct {
	Type      string                 `json:"type"`
	Data      map[string]interface{} `json:"data"`
	MessageId int                    `json:"messageId" default:"-1"`
	Status    string                 `json:"status" default:"success"`
}
