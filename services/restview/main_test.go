package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRestViewReturnsGraphData(t *testing.T) {
	router := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"product":{"id":"p1","name":"Compact Sofa","stock":7,"price":{"amount":19.99,"currency":"USD"},"available":true}}}`))
	}))
	defer router.Close()

	rec := httptest.NewRecorder()
	handler(router.URL).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/products/p1", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"stock":7`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}
