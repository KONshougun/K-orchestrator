package task

type State byte

const(
	Pending State = iota
	Processing
	Completed
	Failed 
)