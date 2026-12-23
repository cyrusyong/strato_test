package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec(`CREATE TABLE users (
		user                       TEXT PRIMARY KEY NOT NULL,
		create_date                DATE,
		password_change_date       DATE,
		days_since_password_change INTEGER,
		account_last_access_date   DATE,
		days_since_last_access     INTEGER,
		mfa                        BOOLEAN NOT NULL CHECK (mfa IN (0, 1))
	)`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func addUser(t *testing.T, db *sql.DB, name string, passwordDate, accessDate any, mfa bool) {
	t.Helper()
	_, err := db.Exec(
		"INSERT INTO users (user, password_change_date, account_last_access_date, mfa) VALUES (?, ?, ?, ?)",
		name, passwordDate, accessDate, mfa,
	)
	if err != nil {
		t.Fatal(err)
	}
}

func onlyUser(t *testing.T, db *sql.DB, date string) User {
	t.Helper()
	users, err := listUsers(db, date)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 {
		t.Fatalf("got %d users, want 1", len(users))
	}
	return users[0]
}

func checkDays(t *testing.T, field string, got *int, want int) {
	t.Helper()
	if got == nil {
		t.Errorf("%s = null, want %d", field, want)
	} else if *got != want {
		t.Errorf("%s = %d, want %d", field, *got, want)
	}
}

func TestDayCounts(t *testing.T) {
	tests := []struct {
		name, from, today string
		want              int
	}{
		{"one year", "2025-12-22", "2026-12-22", 365},
		{"same day", "2026-12-22", "2026-12-22", 0},
		{"yesterday", "2026-12-21", "2026-12-22", 1},
		{"future date", "2026-12-23", "2026-12-22", -1},
		{"across new year", "2025-12-31", "2026-01-01", 1},
		{"leap year February", "2024-02-28", "2024-03-01", 2},
		{"normal year February", "2025-02-28", "2025-03-01", 1},
		{"from leap day", "2024-02-29", "2025-02-28", 365},
		{"year containing leap day", "2023-03-01", "2024-03-01", 366},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newTestDB(t)
			addUser(t, db, "u", tt.from, tt.from, false)
			u := onlyUser(t, db, tt.today)
			checkDays(t, "password days", u.DaysSincePasswordChange, tt.want)
			checkDays(t, "access days", u.DaysSinceLastAccess, tt.want)
		})
	}
}

func TestBadDates(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{"no date", nil},
		{"empty", ""},
		{"not a date", "yesterday"},
		{"February 30", "2025-02-30"},
		{"February 29 in a normal year", "2025-02-29"},
		{"month 13", "2025-13-01"},
		{"day 0", "2025-01-00"},
		{"US format", "12/22/2025"},
		{"slashes", "2025/12/22"},
		{"no separators", "20251222"},
		{"no leading zeros", "2025-1-5"},
		{"with time", "2025-12-22 10:00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newTestDB(t)
			addUser(t, db, "u", tt.value, tt.value, false)
			u := onlyUser(t, db, "2026-12-22")
			if u.DaysSincePasswordChange != nil {
				t.Errorf("password days = %d, want null", *u.DaysSincePasswordChange)
			}
			if u.DaysSinceLastAccess != nil {
				t.Errorf("access days = %d, want null", *u.DaysSinceLastAccess)
			}
		})
	}
}

func TestMFA(t *testing.T) {
	for _, want := range []bool{true, false} {
		db := newTestDB(t)
		addUser(t, db, "u", nil, nil, want)
		if got := onlyUser(t, db, "2026-12-22").MFA; got != want {
			t.Errorf("mfa = %v, want %v", got, want)
		}
	}
}

func request(db *sql.DB, method, url string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	newHandler(db).ServeHTTP(w, httptest.NewRequest(method, url, nil))
	return w
}

func decodeUsers(t *testing.T, w *httptest.ResponseRecorder) []User {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var users []User
	if err := json.Unmarshal(w.Body.Bytes(), &users); err != nil {
		t.Fatal(err)
	}
	return users
}

func TestEmptyTable(t *testing.T) {
	w := request(newTestDB(t), "GET", "/api/users")
	decodeUsers(t, w)
	if got := w.Body.String(); got != "[]\n" {
		t.Errorf("body = %q, want []", got)
	}
}

func TestEndpoint(t *testing.T) {
	db := newTestDB(t)
	today := time.Now().Format(time.DateOnly)
	addUser(t, db, "b", "2025-12-22", "2026-12-21", true)
	addUser(t, db, "a", today, today, false)

	t.Run("given date", func(t *testing.T) {
		users := decodeUsers(t, request(db, "GET", "/api/users?date=2026-12-22"))
		if len(users) != 2 || users[0].User != "a" || users[1].User != "b" {
			t.Fatalf("users = %+v, want a then b", users)
		}
		checkDays(t, "password days", users[1].DaysSincePasswordChange, 365)
		checkDays(t, "access days", users[1].DaysSinceLastAccess, 1)
	})

	t.Run("defaults to today", func(t *testing.T) {
		users := decodeUsers(t, request(db, "GET", "/api/users"))
		checkDays(t, "password days", users[0].DaysSincePasswordChange, 0)
	})

	errors := []struct {
		name, method, url string
		want              int
	}{
		{"wrong format date", "GET", "/api/users?date=12/22/2026", http.StatusBadRequest},
		{"impossible date", "GET", "/api/users?date=2025-02-30", http.StatusBadRequest},
		{"POST", "POST", "/api/users", http.StatusMethodNotAllowed},
		{"unknown path", "GET", "/api/nope", http.StatusNotFound},
	}
	for _, tt := range errors {
		t.Run(tt.name, func(t *testing.T) {
			if got := request(db, tt.method, tt.url).Code; got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}
