package main

import (
	"chat/network"
)

func main() {

	server := network.NewServer()

	server.Start()

}
