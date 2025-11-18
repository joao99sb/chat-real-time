package internal

import (
	"fmt"
	"net"
)

type Message struct {
	RoomID          string
	UserID          string
	UserName        string
	Content         string
	IsServerMessage bool
}

type Receiver struct {
	Conn         net.Conn
	Message      string
	IsFromServer bool
}

type Hub struct {
	Rooms           map[string]*Room
	Broadcast       chan *Message
	RegisterChan    chan *User
	UnregisterChan  chan *User
	SendMessageChan chan Receiver
}

func NewHub() *Hub {
	return &Hub{
		Rooms:           make(map[string]*Room),
		Broadcast:       make(chan *Message),
		RegisterChan:    make(chan *User),
		UnregisterChan:  make(chan *User),
		SendMessageChan: make(chan Receiver),
	}
}

func (h *Hub) Run() {

	go h.HandleBroadcasts()
	go h.HandleRegisters()

	go h.HandleUnregisters()

}

func (h *Hub) HandleBroadcasts() {
	for message := range h.Broadcast {
		fmt.Printf("[HUB BROADCAST] room=%q user=%q content=%q\n", message.RoomID, message.UserName, message.Content)
		room, exists := h.Rooms[message.RoomID]
		if !exists {
			fmt.Printf("[HUB BROADCAST] room %q not found, skipping\n", message.RoomID)
			continue
		}

		formattedMessage := fmt.Sprintf("%s: %s", message.UserName, message.Content)

		if message.IsServerMessage {
			formattedMessage = message.Content
		}

		for _, User := range room.Users {

			if User.ID.String() == message.UserID {
				continue
			}

			h.SendMessageToReceiver(Receiver{
				Conn:         User.Conn,
				Message:      formattedMessage,
				IsFromServer: message.IsServerMessage,
			})

		}
	}
}

func (h *Hub) HandleRegisters() {
	for user := range h.RegisterChan {
		fmt.Printf("[HUB REGISTER] user=%q id=%v room=%q\n", user.Name, user.ID, user.RoomID)
		h.registerUser(user)
	}
}

func (h *Hub) HandleUnregisters() {
	for user := range h.UnregisterChan {
		fmt.Printf("[HUB UNREGISTER] user=%q id=%v room=%q\n", user.Name, user.ID, user.RoomID)
		h.unregisterUser(user)
	}
}

func (h *Hub) registerUser(user *User) {
	fmt.Printf("Registering user: %v\n", user.ID)

	h.AddUserToRoom(user, user.RoomID)

	msg := &Message{
		RoomID:          user.RoomID,
		UserID:          user.ID.String(),
		UserName:        user.Name,
		Content:         "User " + user.Name + " has joined the chat.\n",
		IsServerMessage: true,
	}

	h.Broadcast <- msg

	h.SendMessageToReceiver(Receiver{
		Conn:         user.Conn,
		Message:      "Welcome to the chat server!",
		IsFromServer: true,
	})

}

func (h *Hub) unregisterUser(user *User) {

	fmt.Printf("Unregistering User: %v, %v\n", user.ID, user.Conn.LocalAddr())

	logoutMessage := fmt.Sprintf("User %s has disconnected.\n", user.Name)
	msg := &Message{
		RoomID:          user.RoomID,
		UserID:          user.ID.String(),
		UserName:        user.Name,
		Content:         logoutMessage,
		IsServerMessage: true,
	}
	h.RemoveUserFromRoom(user, user.RoomID)
	h.Broadcast <- msg

}

func (h *Hub) ChekRoom(roomId string) error {

	if err := h.ChekRoomExists(roomId); err != nil {
		return err
	}

	room := h.Rooms[roomId]

	isRoomFull := room.IsFull()
	if isRoomFull {
		return fmt.Errorf("room %v is full", roomId)
	}

	return nil
}

func (h *Hub) ChekRoomExists(roomId string) error {

	_, exists := h.Rooms[roomId]
	if !exists {
		return fmt.Errorf("room %v does not exist", roomId)
	}
	return nil

}

func (h *Hub) AddUserToRoom(User *User, roomId string) {
	room, exists := h.Rooms[roomId]
	if !exists {
		return
	}
	room.AddUserToRoom(User)
}

func (h *Hub) RemoveUserFromRoom(User *User, roomId string) {
	room, exists := h.Rooms[roomId]
	if !exists {
		return
	}
	room.RemoveUserFromRoom(User)
}

func (h *Hub) SendMessageToReceiver(r Receiver) {
	fmt.Printf("[HUB SEND] conn=%v msg=%q\n", r.Conn.RemoteAddr(), r.Message)
	h.SendMessageChan <- r
}
