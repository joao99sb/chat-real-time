package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"chat/network"
)

func main() {
	client := network.NewClient()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter server address : ")
	addrInput, _ := reader.ReadString('\n')
	addrInput = strings.TrimSpace(addrInput)

	var addr string
	if addrInput != "" {
		addr = addrInput
	} else if len(os.Args) > 1 {
		addr = os.Args[1]
	}

	// Retry a few times to handle transient ngrok issues
	var err error
	for i := 1; i <= 3; i++ {
		fmt.Printf("Connecting (attempt %d) to %s...\n", i, addr)
		err = client.Start(addr)
		if err == nil {
			fmt.Println("Connected.")
			break
		}
		fmt.Printf("Error: %v\n", err)
		time.Sleep(time.Second * time.Duration(i))
	}
	if err != nil {
		fmt.Printf("Failed to connect after retries: %v\n", err)
		os.Exit(1)
	}

	// Handle Ctrl+C or termination signals to close client gracefully
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigs
		fmt.Println("\nSignal received, shutting down client...")
		client.Close()
	}()

	// Wait until client is closed (server disconnected or signal received)
	client.Wait()
}
