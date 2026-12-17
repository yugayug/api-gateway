package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"orders":[{"id":1,"item":"Laptop (from real backend)"}]}`)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "9001"
	}
	fmt.Println("Orders backend running on port " + port)
	http.ListenAndServe(":"+port, nil)
}