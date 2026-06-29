package main

import (
  "reflect"
  "testing"
  )

func withRecipes(t *testing.T, rs []Recipe) {
  t.Helper()
  orig := recipes
  recipes = rs
  t.Cleanup(func() { recipes = orig })
  }

func TestBuildShoppingList_DedupesAcrossRecipes(t *testing.T) {
  withRecipes(t, []Recipe{
    {ID: 1, Name: "Pasta", Ingredients: []string{"Tomato", "garlic", "pasta"}},
    {ID: 2, Name: "Salsa", Ingredients: []string{"tomato", " Garlic ", "onion"}},
    })

  items, unknown := buildShoppingList([]int{1, 2})

  want := []string{"garlic", "onion", "pasta", "Tomato"}
  if !reflect.DeepEqual(items, want) {
    t.Errorf("items = %v, want %v", items, want)
    }
  if len(unknown) != 0 {
    t.Errorf("unknown = %v, want empty", unknown)
    }
  }

func TestBuildShoppingList_ReportsUnknownIDs(t *testing.T) {
  withRecipes(t, []Recipe{
    {ID: 1, Name: "Pasta", Ingredients: []string{"pasta"}},
    })

  items, unknown := buildShoppingList([]int{1, 99})

  if len(items) != 1 || items[0] != "pasta" {
    t.Errorf("items = %v, want [pasta]", items)
    }
  if !reflect.DeepEqual(unknown, []int{99}) {
    t.Errorf("unknown = %v, want [99]", unknown)
    }
  }

func TestBuildShoppingList_SkipsEmptyIngredients(t *testing.T) {
  withRecipes(t, []Recipe{
    {ID: 1, Name: "Edge", Ingredients: []string{"  ", "", "salt"}},
    })

  items, _ := buildShoppingList([]int{1})

  want := []string{"salt"}
  if !reflect.DeepEqual(items, want) {
    t.Errorf("items = %v, want %v", items, want)
    }
  }
