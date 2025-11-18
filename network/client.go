package network

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
	"sync"
)

type Client struct {
	Conn        net.Conn
	UserId      string
	SendMessage chan string
	RecvMessage chan string
	done        chan struct{}
	closeOnce   sync.Once
}

func NewClient() *Client {
	return &Client{
		SendMessage: make(chan string),
		RecvMessage: make(chan string),
		done:        make(chan struct{}),
	}
}

// Close signals the client to stop and closes the underlying connection.
func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.done)
		c.Disconnect()
	})
}

// Wait blocks until the client is closed.
func (c *Client) Wait() {
	<-c.done
}

func (c *Client) Start(addr string) error {
	// Normalize scheme (e.g., tcp://host:port -> host:port)
	if strings.Contains(addr, "://") {
		if u, err := url.Parse(addr); err == nil && u.Host != "" {
			addr = u.Host
		}
	}
	// Basic validation
	if !strings.Contains(addr, ":") {
		return fmt.Errorf("invalid address (expected host:port): %s", addr)
	}
	if err := c.Connect(addr); err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}
	go c.WaitForMessage()
	go c.WriteMessage()
	return nil
}

func (c *Client) Connect(address string) error {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return err
	}
	c.Conn = conn
	return nil
}

func (c *Client) Disconnect() error {
	if c.Conn != nil {
		return c.Conn.Close()
	}
	return nil
}

func (c *Client) WriteMessage() {
	for {
		clientReader := bufio.NewReader(os.Stdin)
		message, err := clientReader.ReadString('\n')
		if err != nil {
			// Handle error (e.g., disconnect)
			c.Close()
			break
		}
		select {
		case <-c.done:
			return
		default:
		}
		err = SendMessageToServer(c.Conn, message)
		if err != nil {
			// Handle error (e.g., disconnect)
			c.Close()
			break
		}
	}
}

func (c *Client) WaitForMessage() {
	reader := bufio.NewReader(c.Conn)
	for {
		// Read length prefix (4 bytes)
		var lenBuf [4]byte
		if _, err := io.ReadFull(reader, lenBuf[:]); err != nil {
			fmt.Println("Connection closed by server:", err)
			c.Close()
			break
		}
		size := binary.BigEndian.Uint32(lenBuf[:])
		if size == 0 {
			fmt.Println("Invalid empty frame")
			continue
		}
		payload := make([]byte, size)
		if _, err := io.ReadFull(reader, payload); err != nil {
			fmt.Println("Failed to read frame payload:", err)
			continue
		}
		rpc, err := FromBytes(payload)
		if err != nil {
			fmt.Println("Failed to decode RPC:", err)
			continue
		}
		switch rpc.OP {
		case fmt.Sprint(OPCLEAN):
			clearTerminal()
			if rpc.Message != "" {
				fmt.Println(rpc.Message)
			}
		case fmt.Sprint(OPNOP):
			fmt.Println(rpc.Message)
		default:
			fmt.Println(rpc.Message)
		}
	}
}

func clearTerminal() { fmt.Print("\033[2J\033[H") }

func SendMessageToServer(conn net.Conn, message string) error {
	_, err := fmt.Fprintf(conn, "%s\n", message)
	return err
}
