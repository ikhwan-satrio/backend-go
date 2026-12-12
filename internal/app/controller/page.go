package controller

import (
	"net/http"

	inertia "github.com/petaki/inertia-go"
)

type PageController struct {
	Inertia *inertia.Inertia
}

func (c *PageController) Home(w http.ResponseWriter, r *http.Request) {
	err := c.Inertia.Render(w, r, "Home", map[string]any{
		"message": "Hello from Inertia + Go!",
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
