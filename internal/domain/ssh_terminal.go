package domain

import "time"

// Interactive SSH terminal session status values.
const (
	SSHTerminalStatusConnecting      = "connecting"
	SSHTerminalStatusConnected       = "connected"
	SSHTerminalStatusDisconnected    = "disconnected"
	SSHTerminalStatusError           = "error"
	SSHTerminalStatusHostKeyRequired = "host_key_required"
)

// SSHTerminalOpenRequest requests opening an interactive PTY SSH session against a saved server.
type SSHTerminalOpenRequest struct {
	ServerID      string `json:"server_id"`
	Cols          int    `json:"cols"`
	Rows          int    `json:"rows"`
	Password      string `json:"password,omitempty"`
	SavePassword  bool   `json:"save_password,omitempty"`
	Passphrase    string `json:"passphrase,omitempty"`
	StrictHostKey *bool  `json:"strict_host_key,omitempty"`
}

// SSHTerminalOpenResult summarizes the opened interactive SSH session or a host-key verification prompt.
type SSHTerminalOpenResult struct {
	SessionID     string            `json:"session_id"`
	ServerID      string            `json:"server_id"`
	ServerName    string            `json:"server_name"`
	Host          string            `json:"host"`
	Port          int64             `json:"port"`
	User          string            `json:"user"`
	Status        string            `json:"status"`
	PasswordSaved bool              `json:"password_saved,omitempty"`
	HostKeyPrompt *SSHHostKeyPrompt `json:"host_key_prompt,omitempty"`
	Error         string            `json:"error,omitempty"`
}

// SSHTerminalSessionInfo describes an active interactive SSH terminal session.
type SSHTerminalSessionInfo struct {
	SessionID  string    `json:"session_id"`
	ServerID   string    `json:"server_id"`
	ServerName string    `json:"server_name"`
	Host       string    `json:"host"`
	Port       int64     `json:"port"`
	User       string    `json:"user"`
	Status     string    `json:"status"`
	Cols       int       `json:"cols"`
	Rows       int       `json:"rows"`
	CreatedAt  time.Time `json:"created_at"`
}

// SSHTerminalOutputChunk carries a sequenced base64-encoded stdout/stderr slice or close signal.
type SSHTerminalOutputChunk struct {
	SessionID  string `json:"session_id"`
	Seq        uint64 `json:"seq"`
	DataBase64 string `json:"data_base64"`
	Closed     bool   `json:"closed"`
	ExitError  string `json:"exit_error,omitempty"`
}

// SSHTerminalPollResult returns buffered terminal output chunks since afterSeq.
type SSHTerminalPollResult struct {
	SessionID string                   `json:"session_id"`
	Status    string                   `json:"status"`
	Chunks    []SSHTerminalOutputChunk `json:"chunks"`
	NextSeq   uint64                   `json:"next_seq"`
	Closed    bool                     `json:"closed"`
	ExitError string                   `json:"exit_error,omitempty"`
}
