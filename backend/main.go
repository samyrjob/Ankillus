package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {

	// API routes

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Health endpoint checked !")
	})
	http.HandleFunc("/deploy-request", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			defer r.Body.Close()
			fmt.Fprintf(w, "POST request received successfully")
			contentRequest, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "Failed to read request body", http.StatusBadRequest)
				return
			}
			fmt.Println(string(contentRequest))

		} else {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Method Not allowed", http.StatusMethodNotAllowed)
			return

		}
	})

	port := ":8319"
	fmt.Println("Server is running on port" + port)

	// Start server on port specified above
	log.Fatal(http.ListenAndServe(fmt.Sprintf(`127.0.0.1%s`, port), nil))
}
