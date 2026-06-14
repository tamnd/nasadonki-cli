package nasadonki

// Flare is a solar flare event from NASA DONKI.
type Flare struct {
	ID             string   `json:"id"`
	BeginTime      string   `json:"begin_time"`
	PeakTime       string   `json:"peak_time"`
	EndTime        string   `json:"end_time"`
	ClassType      string   `json:"class_type"`
	SourceLocation string   `json:"source_location"`
	LinkedEvents   []string `json:"linked_events"`
}

// CME is a coronal mass ejection event from NASA DONKI.
type CME struct {
	ID             string   `json:"id"`
	StartTime      string   `json:"start_time"`
	SourceLocation string   `json:"source_location"`
	Instruments    []string `json:"instruments"`
}

// SEP is a solar energetic particle event from NASA DONKI.
type SEP struct {
	ID          string   `json:"id"`
	EventTime   string   `json:"event_time"`
	Instruments []string `json:"instruments"`
}

// HSS is a high speed stream event from NASA DONKI.
type HSS struct {
	ID        string `json:"id"`
	EventTime string `json:"event_time"`
}

// Notification is a DONKI alert/notification message.
type Notification struct {
	MessageType      string `json:"message_type"`
	MessageID        string `json:"message_id"`
	MessageURL       string `json:"message_url"`
	MessageBody      string `json:"message_body"`
	MessageIssueTime string `json:"message_issue_time"`
}
