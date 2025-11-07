package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type AuditLog struct {
	User      string `json:"user"`
	Action    string `json:"action"`
	Details   string `json:"details"`
	Timestamp string `json:"timestamp"`
}

var db *sql.DB

// ----------------- MySQL Initialization -----------------
func initMySQL() {
	var err error

	// MySQL connection string format:
	db, err = sql.Open("mysql", "root:nishanshu18@tcp(127.0.0.1:3306)/idam_db")
	if err != nil {
		panic(err)
	}

	// Check if connection is successful
	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("✅ MySQL connected successfully!")
}

// ----------------- API Handlers -----------------
func addUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var user User
	json.NewDecoder(r.Body).Decode(&user)

	result, err := db.Exec("INSERT INTO users (username, role) VALUES (?, ?)", user.Username, user.Role)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Failed to add user"))
		return
	}
	id, _ := result.LastInsertId()
	user.ID = id

	db.Exec("INSERT INTO audit_logs (user, action, details, timestamp) VALUES (?, ?, ?, ?)",
		"admin", "added_user", fmt.Sprintf("Added user %s with role %s", user.Username, user.Role), time.Now())

	json.NewEncoder(w).Encode(user)
}

func removeUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	var username string
	err := db.QueryRow("SELECT username FROM users WHERE id=?", id).Scan(&username)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("User not found"))
		return
	}

	db.Exec("DELETE FROM users WHERE id=?", id)
	db.Exec("INSERT INTO audit_logs (user, action, details, timestamp) VALUES (?, ?, ?, ?)",
		"admin", "removed_user", fmt.Sprintf("Removed user %s", username), time.Now())

	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}

func assignRole(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	var input struct {
		Role string `json:"role"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	db.Exec("UPDATE users SET role=? WHERE id=?", input.Role, id)

	var username string
	db.QueryRow("SELECT username FROM users WHERE id=?", id).Scan(&username)

	db.Exec("INSERT INTO audit_logs (user, action, details, timestamp) VALUES (?, ?, ?, ?)",
		"admin", "role_assigned", fmt.Sprintf("Assigned role %s to %s", input.Role, username), time.Now())

	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

func viewUsers(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT id, username, role FROM users")
	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Username, &u.Role)
		users = append(users, u)
	}
	json.NewEncoder(w).Encode(users)
}

func viewAuditLogs(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT user, action, details, timestamp FROM audit_logs ORDER BY id DESC")
	var logs []AuditLog
	for rows.Next() {
		var log AuditLog
		rows.Scan(&log.User, &log.Action, &log.Details, &log.Timestamp)
		logs = append(logs, log)
	}
	json.NewEncoder(w).Encode(logs)
}

// ----------------- Serve Frontend -----------------
func serveFrontend() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)
}

// ----------------- Main -----------------
func main() {
	initMySQL()
	serveFrontend()

	http.HandleFunc("/api/users/add", addUser)
	http.HandleFunc("/api/users/remove", removeUser)
	http.HandleFunc("/api/users/assign-role", assignRole)
	http.HandleFunc("/api/users", viewUsers)
	http.HandleFunc("/api/audit-logs", viewAuditLogs)

	fmt.Println("Server running at http://localhost:8081")
	http.ListenAndServe(":8081", nil)
}
