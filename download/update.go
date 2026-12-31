package download

type Message struct {
	Index  int
	Status Status
	Error  error
}
