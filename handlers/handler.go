package handlers

import (
	"Project-NodeJS-Golang/greenapi"
	"encoding/json"
	"net/http"
)

type Handlers struct {
	client greenapi.Client
}

func NewHandlers(client greenapi.Client) *Handlers {
	return &Handlers{client: client}
}

func (h *Handlers) GetSettingsHandler(w http.ResponseWriter, r *http.Request) {
	var req greenapi.ApiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	data, err := h.client.GetSettings(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (h *Handlers) GetStateInstanceHandler(w http.ResponseWriter, r *http.Request) {
	var req greenapi.ApiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	data, err := h.client.GetStateInstance(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (h *Handlers) SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	var req greenapi.ApiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	data, err := h.client.SendMessage(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (h *Handlers) SendFileByUrlHandler(w http.ResponseWriter, r *http.Request) {
	var req greenapi.ApiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	data, err := h.client.SendFileByUrl(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}
