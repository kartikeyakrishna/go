package main

import (
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, Jenkins Pipeline!")
}

func main() {
	http.HandleFunc("/", helloHandler)
	fmt.Println("Server starting on port 9090...")
	http.ListenAndServe(":9090", nil)
}
