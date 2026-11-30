package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type room struct {

	//hold all current clients in the room
	clients map[*client]bool

	//join is a channel for all clients wishing to join this room
	join chan *client

	//leave is a channel for all clients wishing to leave this room
	leave chan *client

	//forward is a channel that holds incoming messages that should be forwarded to other clients
	forward chan []byte
}

// newRoom creates a new room
func newRoom() *room {
	return &room{
		clients: make(map[*client]bool),
		join:    make(chan *client),
		leave:   make(chan *client),
		forward: make(chan []byte),
	}
}

// run the room
// each room is a seperate thread that should be run independently (as as long as main server is running)
func (r *room) run() {
	for {
		select {
		//adding a user to a channel
		case client := <-r.join:
			r.clients[client] = true
			//removing a user from a channel
		case client := <-r.leave:
			delete(r.clients, client)
			close(client.receive)
			//when recieving a message, forward it to all other clients
		case msg := <-r.forward:
			for client := range r.clients {
				client.receive <- msg
			}
		}
	}
}

var rooms = make(map[string]*room)
var mu sync.Mutex

func getRoom(name string) *room {
	//prevent creating a room with same name when multiple users do that at the same time
	mu.Lock()
	//add to map only after locking
	defer mu.Unlock()

	room, exists := rooms[name]
	if !exists {
		room = newRoom()
		rooms[name] = room
		go room.run()
	}
	return room
}

//upgrade a basic http connection to websocket

const (
	socketBufferSize  = 1024
	messageBufferSize = 256
)

// creates full-duplex connection between our browser and the server
var upgrader = &websocket.Upgrader{ReadBufferSize: socketBufferSize, WriteBufferSize: socketBufferSize}

func (r *room) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	roomName := req.URL.Query().Get("room")
	if roomName == "" {
		http.Error(w, "Room name required", http.StatusBadRequest)
		return
	}

	realRoom := getRoom(roomName)
	if realRoom == nil {
		http.Error(w, "Room not found", http.StatusNotFound)
		return
	}

	socket, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		log.Fatal("ServerHTTP:", err)
		return
	}
	c := &client{
		room:    realRoom,
		socket:  socket,
		receive: make(chan []byte, messageBufferSize),
		name:    fmt.Sprintf("User...%d", rand.Intn(1000)),
	}
	realRoom.join <- c
	defer func() {
		realRoom.leave <- c
	}()
	go c.write()
	c.read()
}
