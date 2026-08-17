// mock/apis/api.go
package apis

import (
	"encoding/json"
	"net/http"
)

func Basic(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Welcome to mock server"))
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	users := []string{"John", "Alex", "Jerry"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(users)
}

func Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200)
	w.Write([]byte("Mock server is healthy"))
}
