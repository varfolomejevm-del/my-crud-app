package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	_ "github.com/lib/pq"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var db *sql.DB

func main() {
	var err error
	connStr := "user=postgres password=mysecretpassword dbname=test sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/users", handleUsers)
	http.HandleFunc("/users/", handleUserByID) // Для запросов с ID, например /users/1

	fmt.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "GET" {
		rows, _ := db.Query("SELECT id, name, email FROM users")
		var users []User
		for rows.Next() {
			var u User
			rows.Scan(&u.ID, &u.Name, &u.Email)
			users = append(users, u)
		}
		json.NewEncoder(w).Encode(users)
	} else if r.Method == "POST" {
		var u User
		json.NewDecoder(r.Body).Decode(&u)
		db.QueryRow("INSERT INTO users(name, email) VALUES($1, $2) RETURNING id", u.Name, u.Email).Scan(&u.ID)
		json.NewEncoder(w).Encode(u)
	}
}

func handleUserByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := strings.TrimPrefix(r.URL.Path, "/users/")

	if r.Method == "PUT" {
		// UPDATE: Изменяем имя юзера по ID
		var u User
		json.NewDecoder(r.Body).Decode(&u)
		db.Exec("UPDATE users SET name=$1, email=$2 WHERE id=$3", u.Name, u.Email, id)
		fmt.Fprintf(w, `{"message": "User updated"}`)
	} else if r.Method == "DELETE" {
		// DELETE: Удаляем юзера по ID
		db.Exec("DELETE FROM users WHERE id=$1", id)
		fmt.Fprintf(w, `{"message": "User deleted"}`)
	}
}
