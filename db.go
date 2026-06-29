package main

  import (
  "database/sql"
  "log"
  "os"

  _ "github.com/lib/pq"
  )

  // DB is the shared database handle used by the recipe store.
  var DB *sql.DB

  // InitDB opens a connection pool to Postgres using the DATABASE_URL
  // environment variable and verifies connectivity with a ping.
  func InitDB() error {
  dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
    dsn = "postgres://localhost:5432/quickbite?sslmode=disable"
  }

  db, err := sql.Open("postgres", dsn)
    if err != nil {
    return err
  }

  if err := db.Ping(); err != nil {
    return err
  }

  DB = db
    log.Println("connected to postgres")
    return nil
}

// migrate creates the recipes table if it does not already exist.
func migrate() error {
  const schema = `
    CREATE TABLE IF NOT EXISTS recipes (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    ingredients TEXT[] NOT NULL DEFAULT '{}'
    );`
    _, err := DB.Exec(schema)
      return err
}
