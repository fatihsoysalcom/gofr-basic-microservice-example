package main

import (
	"fmt"

	"gofr.dev/pkg/gofr"
)

func main() {
	// Initialize a new GoFr application instance.
	// This is the entry point for defining routes and starting the server,
	// representing a single microservice.
	app := gofr.New()

	// Define a GET route at "/hello".
	// This demonstrates a basic endpoint for our microservice.
	// It takes an optional 'name' query parameter and returns a greeting.
	app.GET("/hello", func(c *gofr.Context) (interface{}, error) {
		name := c.Param("name") // Extract 'name' query parameter
		if name == "" {
			name = "World" // Default to 'World' if no name is provided
		}
		// Return a JSON response. GoFr automatically marshals structs/maps to JSON.
		return map[string]string{"message": fmt.Sprintf("Merhaba, %s!", name)}, nil
	})

	// Define another GET route at "/health" for basic health checks.
	// This is a common pattern in microservices to indicate service availability.
	app.GET("/health", func(c *gofr.Context) (interface{}, error) {
		return "OK", nil
	})

	// Start the GoFr server.
	// By default, GoFr listens on port 8000. This makes the microservice accessible.
	app.Run()
}