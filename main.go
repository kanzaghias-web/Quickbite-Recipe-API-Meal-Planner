package main

import (
	"encoding/json"
	"net/http"
)

type Recipe struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Ingredients []string `json:"ingredients"`
}

var recipes = []Recipe{
	{ID: 1, Name: "Pasta", Ingredients: []string{"pasta", "tomato", "garlic"}},
}

func recipesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(recipes)
}

func main() {
	http.HandleFunc("/recipes", recipesHandler)
	http.ListenAndServe(":8080", nil)
}
