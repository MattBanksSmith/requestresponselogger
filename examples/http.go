package examples

import (
	"bytes"
	"fmt"
	"logger"
	"net/http"
)

func example() {
	type request struct {
		user struct {
			UserName string `json:"user_name"`
			ID       int    `json:"id"`
		}
	}
	req, _ := http.NewRequest("POST", "https://api.example.com", bytes.NewBuffer([]byte(`{"user":{"id":123,"name":"Alice"}}`)))
	req.Header.Set("Content-Type", "application/json")

	flatReq, _ := logger.FormatRequest(req)
	for k, v := range flatReq {
		fmt.Printf("%s=%s\n", k, v)
	}
}
