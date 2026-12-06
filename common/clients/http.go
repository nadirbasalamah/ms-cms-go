package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type HTTPClient struct {
	BaseURL     string
	Timeout     int
	APIKey      string
	BearerToken string
	Endpoint    string
	Method      string
}

func InitHTTPClient(baseUrl string, timeout int, apiKey string, bearerToken string) HTTPClient {
	return HTTPClient{
		BaseURL:     baseUrl,
		Timeout:     timeout,
		APIKey:      apiKey,
		BearerToken: bearerToken,
	}
}

func (h *HTTPClient) SendJSON(endpoint, method string, payload map[string]any) (string, error) {
	body, statusCode, err := h.SendJSONWithStatus(endpoint, method, payload)
	if err != nil {
		return body, err
	}
	if statusCode < 200 || statusCode >= 300 {
		return body, fmt.Errorf("request failed: %d %s", statusCode, http.StatusText(statusCode))
	}
	return body, nil
}

func (h *HTTPClient) SendJSONWithStatus(endpoint, method string, payload map[string]any) (string, int, error) {
	var requestBody map[string]any
	var requestPayload io.Reader

	if payload != nil {
		requestBody = payload
		jsonData, err := json.Marshal(requestBody)
		if err != nil {
			return "", 0, err
		}
		requestPayload = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, h.BaseURL+endpoint, requestPayload)
	if err != nil {
		return "", 0, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+h.BearerToken)

	client := &http.Client{Timeout: time.Duration(h.Timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}

	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", resp.StatusCode, err
	}

	return string(bodyBytes), resp.StatusCode, nil
}

func (h *HTTPClient) SendFormEncoded(endpoint, method string, payload map[string]string) (string, error) {
	var requestBody map[string]string
	var requestPayload *bytes.Buffer

	if payload != nil {
		requestBody = payload
		values := url.Values{}

		for k, v := range requestBody {
			values.Set(k, v)
		}

		requestPayload = bytes.NewBufferString(values.Encode())

	}

	req, err := http.NewRequest(method, h.BaseURL+endpoint, requestPayload)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Key", h.APIKey)

	client := &http.Client{Timeout: time.Duration(h.Timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	isFailed := resp.StatusCode < 200 || resp.StatusCode >= 300

	if isFailed {
		return string(bodyBytes), fmt.Errorf("request failed: %s", resp.Status)
	}

	return string(bodyBytes), nil
}
