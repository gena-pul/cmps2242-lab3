// main.go:
package main

import (
    "fmt"
    "net/http"
	"math/rand"
	"time"
)

func home(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome to the Shapes API"))
}

func health(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Server is running"))
}

func about(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Genevieve"))
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
    now := time.Now().Format("2006-01-02 15:04:05")
    w.Write([]byte(now))
}

func randomHandler(w http.ResponseWriter, r *http.Request) {
    n := rand.Intn(100)
	w.Write([]byte(fmt.Sprintf("%d", n)))
}

func main() {
    mux := http.NewServeMux()

    mux.HandleFunc("/", home)
    mux.HandleFunc("/health", health)
    mux.HandleFunc("/about", about)
    mux.HandleFunc("/time", timeHandler)
    mux.HandleFunc("/random", randomHandler)

    fmt.Println("Server running on :4000")
    http.ListenAndServe(":4000", mux)
}