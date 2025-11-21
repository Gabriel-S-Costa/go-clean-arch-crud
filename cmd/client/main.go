package main

import (
	"Golang/go_clean_arch/internal/models"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	req := models.CreateUserRequest{
		Name:  "Gabriel",
		Email: "gabriel@email.com",
	}

	b, err := json.Marshal(req)
	if err != nil {
		panic(err)
	}

	resp, err := http.Post("http://localhost:8080/users", "application/json", bytes.NewReader(b))
	if err != nil {
		panic(err)
	}

	if resp.StatusCode != http.StatusCreated {
		var responseAPI models.ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&responseAPI); err != nil {
			panic(err)
		}

		panic(responseAPI.Reason)
	}

	var responseAPI models.CreateUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&responseAPI); err != nil {
		panic(err)
	}

	fmt.Println("new user created", responseAPI)
}
