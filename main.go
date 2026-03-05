package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"text/template"

	_ "github.com/go-sql-driver/mysql"
)

type Contact struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	OrderNumber string `json:"order_number"`
	Message     string `json:"message"`
	Spam        string `json:"spam"`
}

type APIResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

var db *sql.DB

func main() {

	var err error

	dsn := "root:@tcp(127.0.0.1:3306)/concert_db?parseTime=true"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Database not reachable:", err)
	}

	http.HandleFunc("/", serveHome)
	http.HandleFunc("/api/contact", contactHandler)

	log.Println("Server running at http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

// Serve HTML page
func serveHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("index.html"))
	tmpl.Execute(w, nil)
}

// Handle form submission
func contactHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	var contact Contact
	err := json.NewDecoder(r.Body).Decode(&contact)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Status:  "error",
			Message: "Invalid request format",
		})
		return
	}

	// ===== VALIDATION =====

	if contact.Name == "" || contact.Email == "" || contact.Message == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Status:  "error",
			Message: "Required fields cannot be empty",
		})
		return
	}

	// Email format validation
	emailRegex := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	validEmail, _ := regexp.MatchString(emailRegex, contact.Email)

	if !validEmail {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Status:  "error",
			Message: "Invalid email format",
		})
		return
	}

	// Spam protection check
	if contact.Spam != "March 10" && contact.Spam != "10" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Status:  "error",
			Message: "Spam answer is incorrect",
		})
		return
	}

	// ===== INSERT TO DATABASE =====

	query := `
	INSERT INTO contacts (name, email, phone, order_number, message)
	VALUES (?, ?, ?, ?, ?)`

	_, err = db.Exec(query,
		contact.Name,
		contact.Email,
		contact.Phone,
		contact.OrderNumber,
		contact.Message,
	)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(APIResponse{
			Status:  "error",
			Message: "Failed to save data",
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(APIResponse{
		Status:  "success",
		Message: "Your message has been submitted successfully!",
	})
}
