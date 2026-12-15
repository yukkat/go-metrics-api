package helpers

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

type StatusError struct {
	StatusCode int
	Body       string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("server returned status %d: %s", e.StatusCode, e.Body)
}

func SendJSONHelper(client *http.Client, body []byte, url string) error {
	return SendJSONHelperWithKey(client, body, url, "")
}

func SendJSONHelperWithKey(client *http.Client, body []byte, url string, key string) error {
	// Создаём HTTP-запрос
	httpReq, err := http.NewRequest(
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Отправляем запрос
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Проверяем HTTP-статус
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(resp.Body)
		return &StatusError{
			StatusCode: resp.StatusCode,
			Body:       string(responseBody),
		}
	}

	return nil
}
