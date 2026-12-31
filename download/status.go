package download

type Status string

const (
	FinishStatus Status = "FINISH"
	ErrorStatus  Status = "ERROR"
	StartStatus  Status = "START"
)
