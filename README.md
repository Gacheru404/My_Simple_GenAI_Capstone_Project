# Getting Started with Go (Golang) 
## Objective

For this capstone project, I decided to learn a new programming language using Generative AI as my primary learning assistant. I chose Go because I had never used it before, and I wanted to explore something outside my usual front-end development stack.

The goal was to build a minimal web server that displays a message in the browser.



## What is Go?

Go (Golang) is a compiled, statically typed programming language developed at Google. It is designed for simplicity, performance, and scalability.

## Why I Chose Go

As someone with a front-end background, I usually work with JavaScript and UI frameworks. I wanted to explore backend technologies and understand how servers actually work.

Go interested me because:

- It is known for simplicity.
- It is widely used in backend systems.
- Many modern infrastructure tools are written in Go.

## What I Learned About Go

Go is:

- A compiled language (unlike JavaScript).
- Statically typed.
- Designed for performance and simplicity.

One thing I found interesting is how minimal the syntax is compared to other backend languages.

## System Requirements

- Windows OS (used for this project)
- Go installed from https://go.dev/dl/
- VS Code
- PowerShell

## Installation Steps

1. Download Go from https://go.dev/dl/
2. Install the package.
3. Verify installation:

go version

4. Create project folder:

mkdir go-toolkit
cd go-toolkit

5. Initialize module:

go mod init hello-go

6. Run the server:

go run main.go

## Minimal Working Example

The following code creates a simple web server that runs on port 8080:

### Code

```go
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

	// Simple "fake AI" logic
	msg := strings.ToLower(message)
	var response string
	switch {
	case strings.Contains(msg, "hello"):
		response = "Hello! How are you today?"
	case strings.Contains(msg, "how are you"):
		response = "I'm just a Go server, but I feel great!"
	case strings.Contains(msg, "help"):
		response = "You can ask me anything about this Go server!"
	default:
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

```
---

# AI Prompt Journal
### Prompt 1:
AI explained that Go is a compiled, statically typed language created by Google and commonly used for backend systems.This helped me understand why Go is efficient and suitable for server-side development.

### Prompt 2:
AI provided a basic example using the net/http package and explained how to handle requests which I found to be very helpful. It gave me a working starting point.

### Prompt 3:
AI explained that the file did not exist in the current directory. This helped me understand how Go runs files and how file structure works.


## Common Issues & Fixes

### Issue 1: 'main.go' not recognized
Cause: Tried to run the file directly instead of using go run.
Fix: Use command:
go run main.go

---

### Issue 2: File not found error
Cause: main.go was not created in the correct directory.
Fix: Created the file inside go-toolkit folder.


## References

- Official Go Documentation: https://go.dev/doc/
- Go Tour: https://tour.golang.org/

