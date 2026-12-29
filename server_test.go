package main

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer() *httptest.Server {
	return httptest.NewServer(NewServer(NewStore()).Mux())
}

// TestCRUD exercises the add, list, complete and delete paths over HTTP.
//
// The complete and delete actions respond with a 303 redirect to "/", so the
// test follows the redirect (the client does this by default) and asserts on
// the resulting index page, which reflects the change.
func TestCRUD(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()
	client := srv.Client()

	// Add.
	resp, err := postForm(client, srv.URL+"/todos", map[string]string{"text": "buy milk"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("add: status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	_ = resp.Body.Close()

	// List.
	body, err := getIndex(client, srv.URL)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if !strings.Contains(body, "buy milk") {
		t.Fatalf("list: body does not contain the added todo text")
	}

	// Complete (redirects to the index page).
	resp, err = postForm(client, srv.URL+"/todos/1/complete", nil)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	resp.Body.Close()
	body, err = getIndex(client, srv.URL)
	if err != nil {
		t.Fatalf("list after complete: %v", err)
	}
	if !strings.Contains(body, "class='todo done'") {
		t.Fatalf("complete: body does not reflect done state")
	}

	// Delete (redirects to the index page).
	resp, err = postForm(client, srv.URL+"/todos/1/delete", nil)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	resp.Body.Close()
	body, err = getIndex(client, srv.URL)
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if strings.Contains(body, html.EscapeString("buy milk")) {
		t.Fatalf("delete: todo still present after delete")
	}

	// DELETE verb on a missing id -> 404.
	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/todos/99", nil)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("delete missing: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("delete missing: status = %d, want 404", resp.StatusCode)
	}
}

// getIndex fetches the index page (GET /) and returns its body.
func getIndex(client *http.Client, url string) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	return readAll(resp)
}
