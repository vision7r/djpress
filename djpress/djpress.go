package djpress

import (
	"fmt"
	"net/http"
)

// RouteHandler is our custom type for GoExpress route logic
type RouteHandler func(c *Context)

type Engine struct {
	// Updated the map to use the new RouteHandler type
	router map[string]RouteHandler
}

func New() *Engine {
	return &Engine{router: make(map[string]RouteHandler)}
}

// GET now accepts the GoExpress RouteHandler type
func (e *Engine) GET(path string, handler RouteHandler) {
	e.router["GET-"+path] = handler
}

// POST registers a new POST route for creating data
func (e *Engine) POST(path string, handler RouteHandler) {
	e.router["POST-"+path] = handler
}

// PUT registers a new PUT route for updating data
func (e *Engine) PUT(path string, handler RouteHandler) {
	e.router["PUT-"+path] = handler
}

// DELETE registers a new DELETE route for deleting data
func (e *Engine) DELETE(path string, handler RouteHandler) {
	e.router["DELETE-"+path] = handler
}

// ServeHTTP is the entry point for all HTTP requests to our server
func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := r.Method + "-" + r.URL.Path
	if routeHandler, ok := e.router[key]; ok {

		//UPGRADE 2: Package the raw Go variables into our custom Context
		c := newContext(w,r)

		// Pass the Context to the developer's code
		routeHandler(c)

	} else {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "404 NOT FOUND: %s\n", r.URL)
	}
}

func (e *Engine) Run(addr string) error {
	fmt.Printf("djpress is running on %s...\n", addr)
	return http.ListenAndServe(addr, e)
}

