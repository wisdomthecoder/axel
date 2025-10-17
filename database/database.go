package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "axel"
	password = "axel0000"
	dbname   = "axel_db"
)

var DB *sql.DB

func ConnectDB() {
	psqlinfo := fmt.Sprintf("host=%s port=%d user=%s "+"password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	var err error
	DB, err = sql.Open("postgres", psqlinfo)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ Connected to the database!")

}

func CreateTable() {
	query := `CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE IF NOT EXISTS schools (
  id TEXT PRIMARY KEY DEFAULT encode(gen_random_bytes(12), 'hex'),
  name TEXT NOT NULL,
  subdomain TEXT UNIQUE NOT NULL,
  email TEXT,
  phone TEXT,
  address TEXT,
  test_link TEXT,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  is_active BOOLEAN DEFAULT true
);
	`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Schools Table Created!")
}
