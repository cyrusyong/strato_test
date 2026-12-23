package main

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

const query = `
SELECT user,
       CAST(create_date AS TEXT),
       CAST(password_change_date AS TEXT),
       CAST(julianday('now', 'localtime', 'start of day') - julianday(CASE WHEN date(password_change_date, '+0 days') = password_change_date THEN password_change_date END) AS INTEGER),
       CAST(account_last_access_date AS TEXT),
       CAST(julianday('now', 'localtime', 'start of day') - julianday(CASE WHEN date(account_last_access_date, '+0 days') = account_last_access_date THEN account_last_access_date END) AS INTEGER),
       mfa
FROM users
ORDER BY user`

type User struct {
	User                    string  `json:"user"`
	CreateDate              *string `json:"create_date"`
	PasswordChangeDate      *string `json:"password_change_date"`
	DaysSincePasswordChange *int    `json:"days_since_password_change"`
	AccountLastAccessDate   *string `json:"account_last_access_date"`
	DaysSinceLastAccess     *int    `json:"days_since_last_access"`
	MFA                     bool    `json:"mfa"`
}

func listUsers(db *sql.DB) ([]User, error) {
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.User, &u.CreateDate, &u.PasswordChangeDate, &u.DaysSincePasswordChange, &u.AccountLastAccessDate, &u.DaysSinceLastAccess, &u.MFA); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func main() {
	path := cmp.Or(os.Getenv("DB_PATH"), "../users.db")
	addr := cmp.Or(os.Getenv("ADDR"), "localhost:8080")

	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("open %s: %v", path, err)
	}

	http.HandleFunc("GET /api/users", func(w http.ResponseWriter, r *http.Request) {
		users, err := listUsers(db)
		if err != nil {
			log.Printf("list users: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(users); err != nil {
			log.Printf("write response: %v", err)
		}
	})

	server := &http.Server{Addr: addr, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("listening on http://%s/api/users", addr)
	log.Fatal(server.ListenAndServe())
}
