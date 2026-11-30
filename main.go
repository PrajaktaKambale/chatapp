package main

import (
	"flag"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"path/filepath"
	"sync"
	"time"
)

type templateHandler struct {
	once     sync.Once
	filename string
	templ    *template.Template
}

// handling the template from our server
func (t *templateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	t.templ = template.Must(template.ParseFiles(filepath.Join("templates", t.filename)))
	t.templ.Execute(w, r)
}

func main() {
	//make every randomly generated number for users unique as if 2 users join and both gets same number then it will create problems
	rand.Seed(time.Now().UnixNano())

	var addr = flag.String("addr", ":8080", "http service address")
	flag.Parse()

	log.Println("Starting chat WebSocket server")

	r := newRoom()

	http.Handle("/static/", http.StripPrefix("/static", http.FileServer(http.Dir("./static"))))
	http.Handle("/", &templateHandler{
		filename: "index.html",
	})
	http.Handle("/chat", &templateHandler{
		filename: "chat.html",
	})

	http.HandleFunc("/room", func(w http.ResponseWriter, r *http.Request) {
		roomName := r.URL.Query().Get("room")

		if roomName == "" {
			http.Error(w, "Roomname required", http.StatusBadRequest)
			return
		}
		realRoom := getRoom(roomName)
		realRoom.ServeHTTP(w, r)
	})

	go r.run()

	//start the web server

	log.Printf("chatapp WebSocket server listening on %s", *addr)

	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Fatalf("ListenAndServe error: %v", err)
	}

}
