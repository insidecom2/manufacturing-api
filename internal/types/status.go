package types

type WorkflowStatus string
type Status string

const (
	WorkflowBlocked    WorkflowStatus = "BLOCKED"
	WorkflowReady      WorkflowStatus = "READY"
	WorkflowInProgress WorkflowStatus = "IN_PROGRESS"
	WorkflowCompleted  WorkflowStatus = "COMPLETED"
	WorkflowCancelled  WorkflowStatus = "CANCELLED"
)

const (
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)
