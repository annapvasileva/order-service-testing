package geostub

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type Response struct {
	Status int
	Body   []byte
	Delay  time.Duration
}

type Request struct {
	Method string
	Path   string
	Header http.Header
	Body   []byte
}

type Stub struct {
	URL string

	mu       sync.Mutex
	response Response
	requests []Request
}

func New(t testing.TB, response Response) *Stub {
	t.Helper()

	stub := &Stub{response: response}

	server := httptest.NewServer(http.HandlerFunc(stub.handle))
	t.Cleanup(server.Close)

	stub.URL = server.URL
	return stub
}

func (s *Stub) SetResponse(response Response) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.response = response
}

func (s *Stub) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]Request(nil), s.requests...)
}

func (s *Stub) handle(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)

	s.mu.Lock()
	s.requests = append(s.requests, Request{
		Method: r.Method,
		Path:   r.URL.Path,
		Header: r.Header.Clone(),
		Body:   body,
	})
	response := s.response
	s.mu.Unlock()

	if response.Delay > 0 {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(response.Delay):
		}
	}

	status := response.Status
	if status == 0 {
		status = http.StatusOK
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(response.Body)
}
