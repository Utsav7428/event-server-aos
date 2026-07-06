package http

import "testing"

func TestParseMethod(t *testing.T) {
	p := NewParser()

	done, err := p.Parse([]byte("GET "))

	if err != nil {
		t.Fatal(err)
	}

	if done {
		t.Fatal("request should not be complete")
	}

	if p.Request().Method != "GET" {
		t.Fatal("wrong method")
	}

	if p.State() != StatePath {
		t.Fatal("wrong state")
	}
}

func TestPartialMethod(t *testing.T) {
	p := NewParser()

	done, err := p.Parse([]byte("GE"))

	if err != nil {
		t.Fatal(err)
	}

	if done {
		t.Fatal("should not be complete")
	}

	if p.Request().Method != "" {
		t.Fatal("method parsed too early")
	}

	if p.State() != StateMethod {
		t.Fatal("wrong state")
	}
}

func TestParseRequestLine(t *testing.T) {
	p := NewParser()

	done, err := p.Parse([]byte("GET / HTTP/1.1\r\n"))

	if err != nil {
		t.Fatal(err)
	}

	if done {
		t.Fatal("request should not be complete")
	}

	req := p.Request()

	if req.Method != "GET" {
		t.Fatal("wrong method")
	}

	if req.Path != "/" {
		t.Fatal("wrong path")
	}

	if req.Version != "HTTP/1.1" {
		t.Fatal("wrong version")
	}

	if p.State() != StateHeaderName {
		t.Fatal("expected header state")
	}
}

func TestPartialVersion(t *testing.T) {
	p := NewParser()

	done, err := p.Parse([]byte("GET / HTTP/1."))

	if err != nil {
		t.Fatal(err)
	}

	if done {
		t.Fatal("should not be complete")
	}

	if p.Request().Version != "" {
		t.Fatal("version parsed too early")
	}
}

func TestParseHeaders(t *testing.T) {
	p := NewParser()

	done, err := p.Parse([]byte(
		"GET / HTTP/1.1\r\n" +
			"Host: localhost\r\n" +
			"User-Agent: curl\r\n" +
			"\r\n",
	))

	if err != nil {
		t.Fatal(err)
	}

	if !done {
		t.Fatal("expected request to be complete")
	}

	req := p.Request()

	if req.Headers["Host"] != "localhost" {
		t.Fatal("missing Host header")
	}

	if req.Headers["User-Agent"] != "curl" {
		t.Fatal("missing User-Agent header")
	}
}

func TestPartialHeader(t *testing.T) {
	p := NewParser()

	done, err := p.Parse([]byte("GET / HTTP/1.1\r\nHost"))

	if err != nil {
		t.Fatal(err)
	}

	if done {
		t.Fatal("should not be complete")
	}

	if p.State() != StateHeaderName {
		t.Fatal("wrong state")
	}
}
