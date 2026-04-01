package main

import (
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

type APIClient struct {
	client *resty.Client
}

func NewAPIClient(baseURL string) *APIClient {
	c := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(10*time.Second).
		SetHeader("Content-type", "application/json")

	return &APIClient{client: c}
}

func (c *APIClient) Register(login, password, passwordConfirm string) error {
	type AuthResponse struct {
		Error string `json:"error"`
	}

	var res AuthResponse
	resp, err := c.client.R().
		SetBody(map[string]string{
			"login":            login,
			"password":         password,
			"password_confirm": passwordConfirm,
		}).
		SetError(&res).
		Post("/auth/sign-up")
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}

	if resp.IsError() {
		return fmt.Errorf("register failed (x-x): %s", res.Error)
	}
	return nil
}

func (c *APIClient) Login(login, password string) (string, error) {
	type AuthResponse struct {
		Token string `json:"token"`
		Error string `json:"error"`
	}

	var res AuthResponse

	resp, err := c.client.R().
		SetBody(map[string]string{
			"login":    login,
			"password": password,
		}).
		SetResult(&res).
		SetError(&res).
		Post("/auth/sign-in")
	if err != nil {
		return "", fmt.Errorf("network error: %w", err)
	}

	if resp.IsError() {
		return "", fmt.Errorf("auth failed (x-x): %s", res.Error)
	}

	c.client.SetAuthToken(res.Token)

	return res.Token, nil
}

func (c *APIClient) CreateAccount(currency string) error {
	type CreateAccResponse struct {
		Currency string `json:"currency"`
	}

	var res CreateAccResponse
}
