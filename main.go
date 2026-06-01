package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type NoteInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

var notes = make([]Note, 0)
var nextID = 0

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/ping", pong)
	mux.HandleFunc("/note", createNote)

	log.Println("Server started on port:", 8080)
	http.ListenAndServe(":8080", mux)
}

func pong(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello, go"))
}

func createNote(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "требуется метод пост", http.StatusBadRequest)
		return
	}

	var input NoteInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Не удалось распарсить json"))
		return
	}

	if len(input.Title) < 5 {
		http.Error(w, "слишком мало символов", http.StatusBadRequest)
		return
	}

	if len(input.Content) < 5 {
		http.Error(w, "слишком мало символов", http.StatusBadRequest)
		return
	}

	note := Note{
		ID: nextID,
		Title: input.Title,
		Content: input.Content,
		CreatedAt: time.Now(), 
	}
	notes = append(notes, note)
	nextID ++
	w.WriteHeader(http.StatusCreated)
}

// инсомния или постман
