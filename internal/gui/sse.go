package gui

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// encodeSSE renders one Server-Sent Event, prefixing every data line as
// required by the text/event-stream format.
func encodeSSE(event string, data []byte) []byte {
	var buf bytes.Buffer
	if event != "" {
		fmt.Fprintf(&buf, "event: %s\n", event)
	}
	for _, line := range bytes.Split(data, []byte("\n")) {
		buf.WriteString("data: ")
		buf.Write(line)
		buf.WriteByte('\n')
	}
	buf.WriteByte('\n')
	return buf.Bytes()
}

func marshalState(st State) ([]byte, error) {
	return json.Marshal(st)
}
