package tasks

type TaskType byte

const (
	GenerateReport TaskType = iota
)

type Task interface {
	TaskType() TaskType
	Payload()
}
