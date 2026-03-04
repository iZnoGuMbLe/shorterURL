package main

import (
	"io"
	"math/rand"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc(`/`, mainPage)
	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}

func generateID() string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

var urls = map[string]string{}

func mainPage(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		originalURL := string(body)
		id := generateID()
		urls[id] = originalURL
		w.WriteHeader(201)
		w.Write([]byte("http://localhost:8080/" + id))
	} else if r.Method == http.MethodGet {
		id := r.URL.Path[1:]
		orignalURL, ok := urls[id]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Location", orignalURL)
		w.WriteHeader(http.StatusTemporaryRedirect)
	} else {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Somethis is krivo"))
	}
}
