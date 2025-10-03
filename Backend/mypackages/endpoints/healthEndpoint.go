package endpoints

import (
	"fmt"
	"net/http"
)

func HealthEndpoint(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Health point working")

}
