package good

import "net/http"

// Health answers that the service is up.
func Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
