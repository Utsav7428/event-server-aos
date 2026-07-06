package http

import (
	"errors"
	"strings"
)

type Parser struct {
	state State

	request *Request

	position   int
	tokenStart int

	headerName string
}

func NewParser() *Parser {
	return &Parser{
		state:   StateMethod,
		request: NewRequest(),
	}
}

func (p *Parser) Request() *Request {
	return p.request
}

func (p *Parser) State() State {
	return p.state
}

var (
	ErrIncomplete = errors.New("incomplete request")
	ErrInvalid    = errors.New("invalid request")
)

func (p *Parser) Parse(buffer []byte) (bool, error) {

	for p.position < len(buffer) {

		b := buffer[p.position]

		switch p.state {

		case StateMethod:
			if b == ' ' {
				p.request.Method = string(buffer[p.tokenStart:p.position])
				p.position++
				p.tokenStart = p.position
				p.state = StatePath
				continue
			}

		case StatePath:
			if b == ' ' {
				p.request.Path = string(buffer[p.tokenStart:p.position])
				p.position++
				p.tokenStart = p.position
				p.state = StateVersion
				continue
			}

		case StateVersion:
			if b == '\r' {
				p.request.Version = string(buffer[p.tokenStart:p.position])
				p.position++
				p.state = StateExpectNewline
				continue
			}
			p.position++
			continue

		case StateExpectNewline:
			if b != '\n' {
				return false, ErrInvalid
			}
			p.position++
			p.tokenStart = p.position
			p.state = StateHeaderName
			continue

		case StateHeaderName:

			if b == '\r' {
				p.position++
				p.state = StateDone // end of headers
				return true, nil
			}

			if b == ':' {

				// MUST be exact slice
				p.headerName = strings.TrimSpace(string(buffer[p.tokenStart:p.position]))
				println("HEADER:", p.headerName)
				p.position++
				p.tokenStart = p.position // value starts here
				p.state = StateHeaderValue
				continue
			}
		case StateHeaderValue:

			if b == '\r' {

				value := strings.TrimSpace(string(buffer[p.tokenStart:p.position]))
				p.request.Headers[p.headerName] = value
				println("value:", value)
				p.position++
				p.state = StateExpectHeaderNewline
				continue
			}

		case StateExpectHeaderNewline:

			if b != '\n' {
				return false, ErrInvalid
			}

			p.position++
			p.tokenStart = p.position // IMPORTANT: new header starts here
			p.state = StateHeaderName
			continue

		case StateDone:
			return true, nil

		default:
			return false, nil
		}

		p.position++
	}

	return false, nil
}
