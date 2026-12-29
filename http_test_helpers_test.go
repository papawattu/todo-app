package main

import (
	"io"
	"net/http"
	"strings"
)

func get(client *http.Client, url string) (*http.Response, error) {
	return client.Get(url)
}

func postForm(client *http.Client, url string, form map[string]string) (*http.Response, error) {
	var body strings.Builder
	first := true
	for k, v := range form {
		if !first {
			body.WriteString("&")
		}
		first = false
		body.WriteString(k + "=" + v)
	}
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body.String()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return client.Do(req)
}

func readAll(resp *http.Response) (string, error) {
	b, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return string(b), err
}
