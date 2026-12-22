package task

type TaskType byte

const (
	NEW_CLIENT TaskType = iota
	NEW_ORDER
	GET_ORDER
	GET_CLIENT
)