package network

import (
	"bufio"
	"chat/internal"
	"fmt"
	"net"
	"strings"
)

type Server struct {
	hub *internal.Hub
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Start() {
	fmt.Println("Server is starting...")

	hub := internal.NewHub()
	s.hub = hub

	roomId1 := s.CreateRoom() // Create a default room for testing
	roomId2 := s.CreateRoom() // Create a default room for testing
	fmt.Printf("Created default room with ID: %s\n", roomId1)
	fmt.Printf("Created default room with ID: %s\n", roomId2)

	go hub.Run()
	go s.ReadMessageFromHub()

	s.loop()
}

func (s *Server) loop() {
	listener, err := net.Listen("tcp", ":3030")
	if err != nil {
		panic(err)
	}
	fmt.Println("Server is listening on port 3030")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {

	user := internal.NewUser(conn)

	name, err := s.AskClientForName(user)
	if err != nil {
		fmt.Println(err)
		conn.Close()
		return
	}
	user.Name = name

	roomId, err := s.AskClientForRoomId(user)
	if err != nil {
		fmt.Println(err)
		conn.Close()
		return
	}

	err = s.hub.ChekRoom(strings.TrimSpace(roomId))
	if err != nil {
		fmt.Println(err)
		rpc := &RPC{Message: "Room does not exist or is full. Disconnecting.", OP: fmt.Sprint(OPNOP)}
		err = s.SendMessageToClient(conn, rpc)
		if err != nil {
			fmt.Println("Error writing to client:", err)
		}
		conn.Close()
		return
	}

	user.RoomID = roomId
	s.hub.RegisterChan <- user
	go user.ReadMessage(s.hub)
}

func (s *Server) AskClientForRoomId(cl *internal.User) (string, error) {

	reader := bufio.NewReader(cl.Conn)

	rpc := &RPC{Message: "Enter Room ID:", OP: fmt.Sprint(OPNOP)}
	err := s.SendMessageToClient(cl.Conn, rpc)
	if err != nil {
		return "", fmt.Errorf("error writing to client %v: %v", cl.ID, err)
	}

	roomId, err := reader.ReadString('\n')
	if err != nil {
		err = fmt.Errorf("error reading room ID from client %v: %v", cl.ID, err)
		return "", err
	}
	// Normalize CRLF from Windows clients
	roomId = strings.TrimRight(roomId, "\r\n")

	fmt.Printf("RoomID (normalized): %q\n", roomId)

	return roomId, nil

}
func (s *Server) AskClientForName(cl *internal.User) (string, error) {

	reader := bufio.NewReader(cl.Conn)

	rpc := &RPC{Message: "Enter your name:", OP: fmt.Sprint(OPNOP)}
	err := s.SendMessageToClient(cl.Conn, rpc)
	if err != nil {
		return "", fmt.Errorf("error writing to client %v: %v", cl.ID, err)
	}

	name, err := reader.ReadString('\n')
	if err != nil {
		err = fmt.Errorf("error reading name from client %v: %v", cl.ID, err)
		return "", err
	}
	// Normalize CRLF from Windows clients
	name = strings.TrimRight(name, "\r\n")

	fmt.Printf("Client Name (normalized): %q\n", name)

	return name, nil

}

// TODO: move to hub
func (s *Server) CreateRoom() string {

	room := internal.NewRoom(5)

	s.hub.Rooms[room.ID] = room
	return room.ID
}

func (s *Server) SendMessageToClient(conn net.Conn, message *RPC) error {
	// Use length-prefixed framing for binary gob payload
	return WriteFramedRPC(conn, message)
}

func (s *Server) ReadMessageFromHub() {
	fmt.Println("Start reading..")
	for message := range s.hub.SendMessageChan {

		rpc := &RPC{Message: message.Message, OP: fmt.Sprint(OPNOP)}

		if message.IsFromServer && strings.Contains(message.Message, "Welcome to the chat server!") {
			rpc = &RPC{Message: message.Message, OP: fmt.Sprint(OPCLEAN)}
		}
		fmt.Println(rpc)
		if err := s.SendMessageToClient(message.Conn, rpc); err != nil {
			fmt.Println("Error sending message to client:", err)
		}
	}

}
