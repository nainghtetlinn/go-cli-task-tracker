package models

const (
	StatusPending    = "pending"
	StatusDone       = "done"
	StatusInProgress = "in progress"
	StatusSkipped    = "skipped"
)

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
}
