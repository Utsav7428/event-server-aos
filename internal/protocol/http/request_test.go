package http

import "testing"

func TestNewRequest(t *testing.T) {

	req := NewRequest()

	if req == nil {
		t.Fatal("request is nil")
	}

	if req.Headers == nil {
		t.Fatal("headers map not initialized")
	}

	if req.Method != "" {
		t.Fatal("unexpected method")
	}

	if req.Path != "" {
		t.Fatal("unexpected path")
	}

	if req.Version != "" {
		t.Fatal("unexpected version")
	}

	if len(req.Body) != 0 {
		t.Fatal("unexpected body")
	}
}
