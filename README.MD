# Concert Contact Form Backend

This is a simple Go backend for handling a concert event contact form. It stores submitted messages in MySQL and provides a JSON API.

# API Endpoint
1. Submit Contact Form
Endpoint	Method	Description
/api/contact	POST	Receives contact form submissions

# Sample Request Body (JSON)
name (required) — Full name
email (required) — Valid email address
phone (optional) — Contact phone
order_number (optional) — Ticket/order number
message (required) — Description of the issue
spam (required) — Answer to the spam protection question (“March 10” or “10”)

# Sample JSON Responses
A. Success (201 Created)
{
  "status": "success",
  "message": "Your message has been submitted successfully!"
}
B. Validation Error (400 Bad Request)
{
  "status": "error",
  "message": "Required fields cannot be empty"
}
{
  "status": "error",
  "message": "Invalid email format"
}
{
  "status": "error",
  "message": "Spam answer is incorrect"
}
C. Wrong Method (405 Method Not Allowed)
{
  "status": "error",
  "message": "Method not allowed"
}
# How to Run Locally

Run the Go server:
go run main.go

Open browser and go to: http://localhost:8080

# Database Setup (MySQL)

Open MySQL (or phpMyAdmin) and run:

CREATE DATABASE concert_db;

USE concert_db;

CREATE TABLE contacts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    order_number VARCHAR(50),
    message TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

# note
Form submission fields name, email, message, and spam are required.
Spam protection must be answered with March 10 or 10.
API responds in JSON format with proper HTTP status codes.