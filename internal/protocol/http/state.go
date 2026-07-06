package http

type State uint8

const (
	StateMethod State = iota
	StatePath
	StateVersion
	StateExpectNewline
	StateHeaderName
	StateHeaderValue
	StateExpectHeaderNewline
	StateDone
)
