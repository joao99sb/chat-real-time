package internal

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID     uuid.UUID
	Name   string
	Conn   net.Conn
	RoomID string
}

func NewUser(conn net.Conn) *User {
	return &User{
		ID:   uuid.New(),
		Conn: conn,
	}
}

// ReadMessage blocks reading from the connection until an error occurs.
// On any read error (including User disconnect) it emits the User on
// the hub's UnregisterChan so the hub can clean up.
func (c *User) ReadMessage(h *Hub) {
	defer func() {
		// Signal unregister when loop ends

		h.UnregisterChan <- c
		c.Conn.Close()
	}()

	reader := bufio.NewReader(c.Conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("[USER READ] id=%v name=%q error=%v\n", c.ID, c.Name, err)
			return
		}

		// Normalize Windows CRLF -> LF then trim outer spaces only
		line = strings.TrimRight(line, "\r\n")
		trimmedLine := strings.Trim(line, " \t") // keep internal spaces

		fmt.Printf("[USER RAW] id=%v name=%q raw=%q trimmed=%q time=%s\n", c.ID, c.Name, line, trimmedLine, time.Now().Format(time.RFC3339Nano))

		if trimmedLine == "" { // ignore purely empty after normalization
			continue
		}

		msg := &Message{
			RoomID:   c.RoomID,
			UserID:   c.ID.String(),
			UserName: c.Name,
			Content:  trimmedLine,
		}
		fmt.Printf("[USER ENQUEUE] room=%v user=%q content=%q\n", c.RoomID, c.Name, trimmedLine)
		h.Broadcast <- msg
	}
}
