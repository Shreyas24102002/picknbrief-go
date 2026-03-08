package gemini

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/Shreyas24102002/picknbrief-go/internal/model"
)

type Client struct {
	url string
	key string
}

func NewClient(url, key string) *Client {
	return &Client{
		url: url,
		key: key,
	}
}

func (client *Client) GenerateContent(prompt string) (*model.Response, error) {
	
	// Creating the request body as per the Gemini API specifications
	
	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
	}

	// Json Body : -
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := http.Post(
		client.url+client.key,
		"application/json",
		bytes.NewBuffer(jsonBody),
	)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var result model.Response

	err = json.NewDecoder(resp.Body).Decode(&result)

	if err != nil {
		return nil, err
	}

	return &result, nil
}
