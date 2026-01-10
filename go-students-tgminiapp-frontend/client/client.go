package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"s2e2-s3e1/go-students-tgminiapp-frontend/models"
	"time"
)

const (
	UserLoginURL = "http://localhost:8080/user/login"
)

type HTTPClient struct {
	Client *http.Client
}

func NewHTTPClient() *HTTPClient {
	return &HTTPClient{
		&http.Client{Timeout: 5 * time.Second},
	}
}

func (c *HTTPClient) LoginUser(email, password string) (models.Response, error) {
	loginData := map[string]string{
		"email":    email,
		"password": password,
	}

	jsonData, err := json.Marshal(loginData)
	if err != nil {
		err = fmt.Errorf("JSON marshal error:%w", err)
		log.Print(err)
		return models.Response{}, err

	}

	req, err := http.NewRequest("POST", UserLoginURL, bytes.NewReader(jsonData))
	if err != nil {
		err = fmt.Errorf("Request creation error: %w", err)
		log.Print(err)
		return models.Response{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		err = fmt.Errorf("Request failed: %w", err)
		log.Print(err)
		return models.Response{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("Login failed: HTTP %d", resp.StatusCode)
		log.Print(err)
		return models.Response{}, err
	}

	var response models.Response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		err = fmt.Errorf("Read response error: %w", err)
		log.Print(err)
		return models.Response{}, err
	}
	err = json.Unmarshal([]byte(body), &response)

	return response, nil
}
