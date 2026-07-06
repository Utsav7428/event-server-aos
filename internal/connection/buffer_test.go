package connection

import "testing"

func TestBuffer(t *testing.T) {

	tests := []struct {
		name string
		data []byte
		want int
	}{
		{
			name: "empty",
			data: nil,
			want: 0,
		},
		{
			name: "hello",
			data: []byte("hello"),
			want: 5,
		},
		{
			name: "long",
			data: []byte("abcdefghijklmnopqrstuvwxyz"),
			want: 26,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			buf := NewBuffer(16)

			buf.Append(tt.data)

			if buf.Len() != tt.want {
				t.Fatalf("expected %d got %d",
					tt.want,
					buf.Len())
			}

			if string(buf.Bytes()) != string(tt.data) {
				t.Fatal("unexpected contents")
			}

			buf.Reset()

			if buf.Len() != 0 {
				t.Fatal("buffer not reset")
			}

		})

	}
}
