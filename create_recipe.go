package main

import (
  "encoding/json"
  "net/http"
  "strings"
  )

// createRecipeRequest is the expected JSON body for POST /recipes.
type createRecipeRequest struct {
  Name string `json:"name"`
  Ingredients []string `json:"ingredients"`
  }

// validate checks that the incoming recipe has the required fields.
func (req createRecipeRequest) validate() []string {
  var errs []string
  if strings.TrimSpace(req.Name) == "" {
    errs = append(errs, "name is required")
    }
  if len(req.Ingredients) == 0 {
    errs = append(errs, "at least one ingredient is required")
    }
  for i, ing := range req.Ingredients {
    if strings.TrimSpace(ing) == "" {
      errs = append(errs, "ingredient at index "+itoa(i)+" is empty")
      }
    }
  return errs
  }

// createRecipeHandler handles POST /recipes, validating the body before
// appending the new recipe to the in-memory store.
func createRecipeHandler(w http.ResponseWriter, r *http.Request) {
  if r.Method != http.MethodPost {
    http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    return
    }

  var req createRecipeRequest
  if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
    http.Error(w, "invalid JSON body", http.StatusBadRequest)
    return
    }

  if errs := req.validate(); len(errs) > 0 {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusUnprocessableEntity)
    json.NewEncoder(w).Encode(map[string][]string{"errors": errs})
    return
    }

  recipe := Recipe{
    ID: len(recipes) + 1,
    Name: req.Name,
    Ingredients: req.Ingredients,
    }
  recipes = append(recipes, recipe)

  w.Header().Set("Content-Type", "application/json")
  w.WriteHeader(http.StatusCreated)
  json.NewEncoder(w).Encode(recipe)
  }
