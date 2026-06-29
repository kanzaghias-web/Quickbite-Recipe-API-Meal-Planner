package main

import (
"encoding/json"
"net/http"
"sort"
"strings"
)

// shoppingListRequest is the JSON body for POST /shopping-list.
type shoppingListRequest struct {
RecipeIDs []int `json:"recipe_ids"`
}

// shoppingListResponse is returned to the caller. Items holds the merged,
// de-duplicated, alphabetically sorted ingredient list. UnknownIDs lists any
// recipe IDs that could not be found so the caller is not left guessing.
type shoppingListResponse struct {
Items []string `json:"items"`
UnknownIDs []int `json:"unknown_ids,omitempty"`
}

// findRecipe returns the recipe with the given ID and whether it exists.
func findRecipe(id int) (Recipe, bool) {
for _, rec := range recipes {
if rec.ID == id {
return rec, true
}
}
return Recipe{}, false
}

// buildShoppingList aggregates the ingredients of the given recipes into a
// single de-duplicated, sorted list. De-duplication is case-insensitive and
// ignores surrounding whitespace, but the original casing of the first
// occurrence is preserved in the output.
func buildShoppingList(ids []int) ([]string, []int) {
seen := make(map[string]string) // normalized -> display form
var unknown []int

for _, id := range ids {
rec, ok := findRecipe(id)
if !ok {
unknown = append(unknown, id)
continue
}
for _, ing := range rec.Ingredients {
display := strings.TrimSpace(ing)
key := strings.ToLower(display)
if key == "" {
continue
}
if _, exists := seen[key]; !exists {
seen[key] = display
}
}
}

items := make([]string, 0, len(seen))
for _, display := range seen {
items = append(items, display)
}
sort.Slice(items, func(i, j int) bool {
return strings.ToLower(items[i]) < strings.ToLower(items[j])
})

return items, unknown
}

// shoppingListHandler handles POST /shopping-list.
func shoppingListHandler(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
return
}

var req shoppingListRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
http.Error(w, "invalid JSON body", http.StatusBadRequest)
return
}
if len(req.RecipeIDs) == 0 {
http.Error(w, "recipe_ids must not be empty", http.StatusUnprocessableEntity)
return
}

items, unknown := buildShoppingList(req.RecipeIDs)

w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(shoppingListResponse{Items: items, UnknownIDs: unknown})
}
