package backend

type ReplyJobThings struct {
	EventID   string `json:"event_id,omitempty"`
	JobID     string `json:"job_id"`
	JobStatus int    `json:"job_status"`
	Message   string `json:"message"`
}
