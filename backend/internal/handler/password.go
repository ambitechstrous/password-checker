package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ambitechstrous/password-checker/internal/httpclient"
)

type CheckRequest struct {
	Password string `json:"password"`
}

type CheckResponse struct {
	Score    int      `json:"score"`
	Strength string   `json:"strength"`
	Feedback []string `json:"feedback"`
}

func CheckPassword(w http.ResponseWriter, r *http.Request) {
	password = r.URL.Query().Get("password")
	endpoint := fmt.Sprintf("https://api.pwnedpasswords.com/range/%s", password)

	resp, err := httpclient.Get[CheckResponse](endpoint)
	if err != nil {
		http.Error(w, "upstream request failed", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
