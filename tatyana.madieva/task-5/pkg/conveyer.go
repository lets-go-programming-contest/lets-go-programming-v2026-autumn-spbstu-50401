package conveyer

type Conveyer struct {
	size     int
	channels map[string]chan string
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}
