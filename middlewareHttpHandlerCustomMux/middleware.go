package main

import "net/http"

const USERNAME = "batman"
const PASSWORD = "secret"

type CustomMux struct {
	http.ServeMux
	middlewares []func(next http.Handler) http.Handler
}

func (c *CustomMux) RegisterMiddleware(next func(next http.Handler) http.Handler) {
	c.middlewares = append(c.middlewares, next)
}

func (c *CustomMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var current http.Handler = &c.ServeMux

	for _, next := range c.middlewares {
		current = next(current)
	}

	current.ServeHTTP(w, r)
}

// $ curl -X GET --user batman:secret http://localhost:9000/student
// $ curl -X GET --user batman:secret http://localhost:9000/student?id=s001

func Auth(w http.ResponseWriter, r *http.Request) bool {
	username, password, ok := r.BasicAuth()

	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}

	isValid := (username == USERNAME) && (password == PASSWORD)

	if !isValid {
		http.Error(w, "wrong username/password", http.StatusUnauthorized)
		return false
	}

	return true
}
