package gui

// connectRequest is the body of POST /api/connect.
type connectRequest struct {
	Address string `json:"address"`
	Vendor  string `json:"vendor"`
}

// commandRequest is the body of POST /api/command.
type commandRequest struct {
	Name string   `json:"name"`
	Args []string `json:"args"`
}

type okResponse struct {
	OK bool `json:"ok"`
}

type errorResponse struct {
	Error string `json:"error"`
}
