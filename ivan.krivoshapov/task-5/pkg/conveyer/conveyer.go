// Package conveyer connects string handlers through named channels.
package conveyer

// Conveyer stores channels and handlers for one run of the pipeline.
type Conveyer struct {
	size     int
	channels map[string]chan string
}

// New creates a conveyer with the given capacity for each data channel.
func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}
