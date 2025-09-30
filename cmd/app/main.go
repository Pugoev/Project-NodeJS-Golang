package main

import (
	"Project-NodeJS-Golang/greenapi"
	"Project-NodeJS-Golang/handlers"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	client := greenapi.NewClient()
	h := handlers.NewHandlers(client)

	http.HandleFunc("/getSettings", h.GetSettingsHandler)
	http.HandleFunc("/getStateInstance", h.GetStateInstanceHandler)
	http.HandleFunc("/sendMessage", h.SendMessageHandler)
	http.HandleFunc("/sendFileByUrl", h.SendFileByUrlHandler)

	// статику (index.html) тоже отдаем
	http.Handle("/", http.FileServer(http.Dir("./web")))

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	fmt.Println("Server running on http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
