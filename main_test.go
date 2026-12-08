package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTaskRoutesDoNotFallThroughToSPA(t *testing.T) {
	mux := http.NewServeMux()
	mountTasks(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	for path, want := range map[string]int{
		"/tasks":               http.StatusNotFound,
		"/tasks/missing":       http.StatusNotFound,
		"/tasks/expire-tokens": http.StatusForbidden,
		"/govig/content":       http.StatusOK,
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
		if w.Code != want {
			t.Errorf("%s: got %d, want %d", path, w.Code, want)
		}
	}
}
