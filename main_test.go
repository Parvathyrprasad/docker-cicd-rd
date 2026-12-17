package main

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHealthEndpoint(t *testing.T) {
    server := newServer()

    req := httptest.NewRequest(http.MethodGet, "/health", nil)
    recorder := httptest.NewRecorder()

    server.ServeHTTP(recorder, req)

    if recorder.Code != http.StatusOK {
        t.Errorf("Expected status 200, got %d", recorder.Code)
    }

    var response map[string]string

    if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
        t.Fatal(err)
    }

    if response["status"] != "ok" {
        t.Errorf("Expected status ok, got %s", response["status"])
    }
}

func TestHelloEndpoint(t *testing.T) {
    server := newServer()

    req := httptest.NewRequest(http.MethodGet, "/hello", nil)
    recorder := httptest.NewRecorder()

    server.ServeHTTP(recorder, req)

    if recorder.Code != http.StatusOK {
        t.Errorf("Expected status 200, got %d", recorder.Code)
    }

    var response map[string]string

    if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
        t.Fatal(err)
    }

    if response["message"] != "hello" {
        t.Errorf("Expected hello, got %s", response["message"])
    }
}

func TestInvalidEndpoint(t *testing.T) {
    server := newServer()

    req := httptest.NewRequest(http.MethodGet, "/invalid", nil)
    recorder := httptest.NewRecorder()

    server.ServeHTTP(recorder, req)

    if recorder.Code != http.StatusNotFound {
        t.Errorf("Expected status 404, got %d", recorder.Code)
    }
}