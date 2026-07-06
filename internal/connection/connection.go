package connection

import "github.com/Utsav7428/event-server-aos/internal/socket"

import httpprotocol "github.com/Utsav7428/event-server-aos/internal/protocol/http"

type Connection struct {
	Socket *socket.Socket

	ReadBuffer  *Buffer
	WriteBuffer *Buffer

	Parser     *httpprotocol.Parser
	readOffset int
	Closed     bool
}

func New(s *socket.Socket) *Connection {

	return &Connection{
		Socket: s,

		ReadBuffer: NewBuffer(4096),

		WriteBuffer: NewBuffer(4096),
		Parser:      httpprotocol.NewParser(),
		Closed:      false,
	}
}
func (c *Connection) Feed(data []byte) (bool, error) {

	// append raw network data
	c.ReadBuffer.Append(data)

	// extract only NEW bytes
	newData := c.ReadBuffer.Bytes()[c.readOffset:]

	done, err := c.Parser.Parse(newData)
	if err != nil {
		return false, err
	}

	// advance offset by consumed bytes
	// (IMPORTANT: parser.position already tracks consumption inside newData)
	c.readOffset = len(c.ReadBuffer.Bytes())

	return done, nil
}
func (c *Connection) Close() error {

	if c.Closed {
		return nil
	}

	c.Closed = true

	return c.Socket.Close()
}
