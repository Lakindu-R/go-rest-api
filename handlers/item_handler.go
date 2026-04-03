package handlers

import (
	"encoding/json"
	"go-rest-api/models"
	"net/http"
)

var items = []models.Item{}

// Post
func AddItem(w http.ResponseWriter, r *http.Request){
	if r.Method != "POST"{
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var newItem models.Item

	err:= json.NewDecoder(r.Body).Decode(&newItem)
	if err != nil || newItem.Name == "" {
		http.Error(w,"Invalid input", http.StatusBadRequest)
		return
	}

	items = append(items, newItem)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newItem)
}

// Get
func GetItems(w http.ResponseWriter, r *http.Request){
	if r.Method != "GET"{
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}
