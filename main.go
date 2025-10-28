package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"sync"
)

type Item struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Borrower string `json:"borrower"`
	Date     string `json:"date"`
}

var (
	dataFile = "data.json"
	data     []Item
	mutex    sync.Mutex
)

func main() {
	loadData()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/logout", logoutHandler)
	http.HandleFunc("/items", authMiddleware(itemsHandler))

	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// ======================
//
//	LOGIN & LOGOUT
//
// ======================
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&creds)

	var role string
	if creds.Username == "admin" && creds.Password == "12345" {
		role = "admin"
	} else if creds.Username == "user" && creds.Password == "user123" {
		role = "user"
	} else {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	cookie := http.Cookie{
		Name:     "session",
		Value:    role,
		Path:     "/",
		HttpOnly: true,
	}
	http.SetCookie(w, &cookie)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"role": role})
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie := http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1}
	http.SetCookie(w, &cookie)
	w.WriteHeader(http.StatusOK)
}

// ======================
//
//	MIDDLEWARE AUTH
//
// ======================
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil || (cookie.Value != "admin" && cookie.Value != "user") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// ======================
//
//	HANDLER ITEMS
//
// ======================
func itemsHandler(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()

	switch r.Method {
	case "GET":
		json.NewEncoder(w).Encode(data)

	case "POST":
		var newItem Item
		json.NewDecoder(r.Body).Decode(&newItem)
		newItem.ID = getNextID()
		data = append(data, newItem)
		saveData()
		json.NewEncoder(w).Encode(newItem)

	case "PUT":
		var updated Item
		json.NewDecoder(r.Body).Decode(&updated)
		for i, item := range data {
			if item.ID == updated.ID {
				data[i] = updated
				break
			}
		}
		saveData()
		json.NewEncoder(w).Encode(updated)

	case "DELETE":
		var del Item
		json.NewDecoder(r.Body).Decode(&del)
		for i, item := range data {
			if item.ID == del.ID {
				data = append(data[:i], data[i+1:]...)
				break
			}
		}
		saveData()
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// ======================
//
//	FILE STORAGE HELPERS
//
// ======================
func loadData() {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		fmt.Println("Data file not found, creating new one...")
		data = []Item{}
		saveData()
		return
	}

	err = json.Unmarshal(file, &data)
	if err != nil {
		log.Fatalf("Failed to parse data.json: %v", err)
	}
}

func saveData() {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Printf("Failed to encode data: %v", err)
		return
	}
	err = ioutil.WriteFile(dataFile, bytes, 0644)
	if err != nil {
		log.Printf("Failed to save data: %v", err)
	}
}

func getNextID() int {
	if len(data) == 0 {
		return 1
	}
	return data[len(data)-1].ID + 1
}
