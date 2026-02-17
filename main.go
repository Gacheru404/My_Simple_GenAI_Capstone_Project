package main

import (
	"fmt"
	"net/http"
	"strings"
)

func handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Developer"
	}

		html := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<head>
		<title>Go Dev Server</title>
		<style>
			body { font-family: Arial, sans-serif; text-align: center; margin-top: 50px; }
			h1 { color: #1E90FF; }
			p { font-size: 18px; }
			input, button { padding: 8px; font-size: 16px; }
		</style>
	</head>
	<body>
		<h1>Hello, %s!</h1>
		<p>Welcome to my AI-learned Go server.</p>

		<h2>Mini AI Chatbot</h2>
		<form action="/chat" method="get">
			<input type="text" name="message" placeholder="Say something..." required />
			<button type="submit">Send</button>
		</form>
	</body>
	</html>
	`, name)

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func chatHandler(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("message")
	if message == "" {
		message = "Hello!"
	}

	// Very simple "AI" logic
	var response string
	msg := strings.ToLower(message)
	if strings.Contains(msg, "hello") {
		response = "Hello! How are you today?"
	} else if strings.Contains(msg, "how are you") {
		response = "I'm just a Go server, but I feel great!"
	} else if strings.Contains(msg, "help") {
		response = "You can ask me anything about this Go server!"
	} else {
		response = "Interesting! Tell me more."
	}

	html := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<head>
		<title>Chatbot Response</title>
		<style>
			body { font-family: Arial; text-align: center; margin-top: 50px; }
			h2 { color: #FF4500; }
		</style>
	</head>
	<body>
		<h2>You said:</h2>
		<p>%s</p>
		<h2>Chatbot says:</h2>
		<p>%s</p>
		<a href="/">Go back home</a>
	</body>
	</html>
	`, message, response)

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func main() {
	http.HandleFunc("/", handler)
	http.HandleFunc("/chat", chatHandler)
	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
