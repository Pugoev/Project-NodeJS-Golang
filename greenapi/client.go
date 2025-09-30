package greenapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ApiRequest struct {
	IdInstance       string `json:"idInstance"`
	ApiTokenInstance string `json:"apiTokenInstance"`
	Phone            string `json:"phone,omitempty"`
	Message          string `json:"message,omitempty"`
	FileUrl          string `json:"fileUrl,omitempty"`
}

type Client interface {
	GetSettings(ApiRequest) ([]byte, error)
	GetStateInstance(ApiRequest) ([]byte, error)
	SendMessage(ApiRequest) ([]byte, error)
	SendFileByUrl(ApiRequest) ([]byte, error)
}

type HTTPClient struct {
	httpClient *http.Client
}

func NewClient() *HTTPClient {
	return &HTTPClient{
		httpClient: &http.Client{},
	}
}

func (c *HTTPClient) callAPI(endpoint, method string, req ApiRequest, body any) ([]byte, error) {
	url := fmt.Sprintf("https://api.green-api.com/waInstance%s/%s/%s",
		req.IdInstance, endpoint, req.ApiTokenInstance)

	var httpReq *http.Request
	var err error

	if body != nil {
		jsonBody, _ := json.Marshal(body)
		httpReq, err = http.NewRequest(method, url, bytes.NewBuffer(jsonBody))
		httpReq.Header.Set("Content-Type", "application/json")
	} else {
		httpReq, err = http.NewRequest(method, url, nil)
	}

	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (c *HTTPClient) GetSettings(req ApiRequest) ([]byte, error) {
	return c.callAPI("getSettings", "GET", req, nil)
}

func (c *HTTPClient) GetStateInstance(req ApiRequest) ([]byte, error) {
	return c.callAPI("getStateInstance", "GET", req, nil)
}

func (c *HTTPClient) SendMessage(req ApiRequest) ([]byte, error) {
	body := map[string]string{
		"chatId":  req.Phone + "@c.us",
		"message": req.Message,
	}
	return c.callAPI("sendMessage", "POST", req, body)
}

func (c *HTTPClient) SendFileByUrl(req ApiRequest) ([]byte, error) {
	body := map[string]string{
		"chatId":   req.Phone + "@c.us",
		"urlFile":  req.FileUrl,
		"fileName": "file",
	}
	return c.callAPI("sendFileByUrl", "POST", req, body)
}
