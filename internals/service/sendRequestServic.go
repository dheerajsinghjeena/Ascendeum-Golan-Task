package service

import (
	"bytes"
	"encoding/json"
	"go-lang-task/internals/models"
	"log"
	"net/http"
)

func SendToSubmitEndpoint(user models.UserRequestStruct) {
	url := "http://localhost:8080/api/submit-process/submit"

	jsonData, err := json.Marshal(user)
	if err != nil {
		log.Println("Error marshalling JSON:", err)
		return
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("Error sending request:", err)
		return
	}
	defer resp.Body.Close()
}
