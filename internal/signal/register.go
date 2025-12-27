package signal

import "log"

func (h *Hub) registerClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if old, exists := h.Clients[client.Id]; exists {
		log.Printf("Client %s already registered", client.Id)
		old.Conn.Close()
		delete(h.Clients, client.Id)
		h.Clients[client.Id] = client
		return
	}

	h.Clients[client.Id] = client
	log.Printf("Client %s registered", client.Id)
}

func (h *Hub) UnregisterClient(client *Client) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if _, exists := h.Clients[client.Id]; exists {
		delete(h.Clients, client.Id)

		// if room, exists := h.Rooms[client.RoomId]; exists {
		// 	delete(room.Clients, client.Id)
		// 	log.Println("Client", client.Id, "left room", client.RoomId)
		// 	if len(room.Clients) == 0 {
		// 		delete(h.Rooms, client.RoomId)
		// 		log.Printf("Room %s deleted (no clients left)", client.RoomId)
		// 	}
		// }
		log.Printf("Client %s unregistered from room %s", client.Id, client.RoomId)
	}
}
