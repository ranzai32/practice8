package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetRate_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"base":"USD","target":"EUR","rate":0.85}`))
	}))
	defer server.Close()

	svc := NewExchangeService(server.URL)
	svc.Client.Timeout = 5 * time.Second

	rate, err := svc.GetRate("USD", "EUR")
	assert.NoError(t, err)
	assert.Equal(t, 0.85, rate)
}

func TestGetRate_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"invalid currency pair"}`))
	}))
	defer server.Close()

	svc := NewExchangeService(server.URL)

	_, err := svc.GetRate("USD", "BAD")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid currency pair")
}

func TestGetRate_MalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not valid json"))
	}))
	defer server.Close()

	svc := NewExchangeService(server.URL)

	_, err := svc.GetRate("USD", "EUR")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "decode error")
}

func TestGetRate_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"base":"USD","target":"EUR","rate":0.85}`))
	}))
	defer server.Close()

	svc := NewExchangeService(server.URL)
	svc.Client.Timeout = 100 * time.Millisecond

	_, err := svc.GetRate("USD", "EUR")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "network error")
}

func TestGetRate_ServerPanic500(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal server error"}`))
	}))
	defer server.Close()

	svc := NewExchangeService(server.URL)

	_, err := svc.GetRate("USD", "EUR")
	assert.Error(t, err)
}

func TestGetRate_EmptyBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(""))
	}))
	defer server.Close()

	svc := NewExchangeService(server.URL)

	_, err := svc.GetRate("USD", "EUR")
	assert.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "decode error"), fmt.Sprintf("expected decode error, got: %v", err))
}
