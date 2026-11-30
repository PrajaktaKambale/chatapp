package main

import (
	"encoding/json"
	"fmt"

	"github.com/gorilla/websocket"
)

// client represents a single user in the chatroom
type client struct {

	//a web scoket for this user
	socket *websocket.Conn

	//receive is a channel to receive message from other clients
	receive chan []byte

	room *room //the room the client is currently in

	name string
}

// send messages function
func (c client) read() {

	//as long as there us an input,forward it
	for {
		_, msg, err := c.socket.ReadMessage()
		if err != nil {
			return
		}

		outgoing := map[string]string{
			"name":    c.name,
			"message": string(msg),
		}
		//c.room.forward <- outgoing

		jsMessage, err := json.Marshal(outgoing)
		if err != nil {
			fmt.Println("Encoding failed:", err)
			continue
		}
		c.room.forward <- jsMessage
	}
}

// used to receive message
func (c client) write() {
	defer c.socket.Close()

	for msg := range c.receive {
		err := c.socket.WriteMessage(websocket.TextMessage, msg)
		if err != nil {
			return
		}
	}
}
