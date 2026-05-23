package desktop

import "time"

type Rect struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

func (r Rect) Width() int {
	return r.Right - r.Left
}

func (r Rect) Height() int {
	return r.Bottom - r.Top
}

type Window struct {
	Handle      string `json:"handle"`
	Title       string `json:"title"`
	ProcessID   uint32 `json:"process_id,omitempty"`
	ProcessName string `json:"process_name,omitempty"`
	Executable  string `json:"executable,omitempty"`
	Rect        Rect   `json:"rect"`
	Active      bool   `json:"active"`
	Visible     bool   `json:"visible"`
}

type Screenshot struct {
	PNG       []byte    `json:"-"`
	MimeType  string    `json:"mime_type"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Source    string    `json:"source"`
	Window    *Window   `json:"window,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Capabilities struct {
	Available        bool     `json:"available"`
	Platform         string   `json:"platform"`
	ReadOnly         bool     `json:"read_only"`
	CanListWindows   bool     `json:"can_list_windows"`
	CanActiveWindow  bool     `json:"can_active_window"`
	CanScreenshot    bool     `json:"can_screenshot"`
	CanAnalyze       bool     `json:"can_analyze"`
	CanInputActions  bool     `json:"can_input_actions"`
	RequiresApproval bool     `json:"requires_approval"`
	Actions          []string `json:"actions"`
	DeniedProcesses  []string `json:"denied_processes"`
	Status           string   `json:"status"`
	Error            string   `json:"error,omitempty"`
}

type Service interface {
	Capabilities() Capabilities
	ListWindows() ([]Window, error)
	ActiveWindow() (Window, error)
	CaptureWindow(handle string) (Screenshot, error)
	CaptureScreen() (Screenshot, error)
	FocusWindow(handle string) (Window, error)
	ClickWindow(handle string, x, y int) (Window, error)
	TypeText(text string) error
	Hotkey(keys string) error
	ScrollWindow(handle string, delta int) (Window, error)
	Wait(durationMS int) error
}
