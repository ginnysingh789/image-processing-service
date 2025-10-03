package endpoints

import (
	"fmt"
	"net/http"
)

func RootEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprintf(w, "Hello from root route")

	} else {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
	}
	// w.Write([]byte("hello from the root"))

}
