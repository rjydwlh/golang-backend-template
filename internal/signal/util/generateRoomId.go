package util

import (
	"math/rand"
	"strconv"
)

func GenerateRoomId() string {
	roomId := ""
	for i := 0; i < 9; i++ {
		roomId += strconv.Itoa(rand.Intn(10))
	}
	return roomId
}
