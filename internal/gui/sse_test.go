package gui

import "testing"

func TestEncodeSSE(t *testing.T) {
	got := string(encodeSSE("state", []byte(`{"status":"idle"}`)))
	want := "event: state\ndata: {\"status\":\"idle\"}\n\n"
	if got != want {
		t.Fatalf("encodeSSE = %q, want %q", got, want)
	}
}

func TestEncodeSSEMultilineData(t *testing.T) {
	got := string(encodeSSE("", []byte("a\nb")))
	want := "data: a\ndata: b\n\n"
	if got != want {
		t.Fatalf("encodeSSE = %q, want %q", got, want)
	}
}

func TestMarshalStateJSON(t *testing.T) {
	data, err := marshalState(State{Status: StatusIdle, Events: []LogEntry{}})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"status":"idle","scanning":false,"connected":false,"connecting":false,"events":[]}` {
		t.Fatalf("marshalState = %s", data)
	}
}
