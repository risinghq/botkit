package bot

import "sync"

// workload counts the messages that the bot still deals with. It is safe for
// concurrent use.
type workload struct {
	mu    sync.Mutex
	count int
	// settled is closed once count is zero. It is nil while nobody waits.
	settled chan struct{}
}

func (w *workload) add() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.count++
}

func (w *workload) done() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.count--
	w.settle()
}

// size is how many messages are left.
func (w *workload) size() int {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.count
}

// wait returns a channel that is closed the first time no message is left.
func (w *workload) wait() <-chan struct{} {
	w.mu.Lock()
	defer w.mu.Unlock()

	settled := make(chan struct{})
	w.settled = settled
	w.settle()

	return settled
}

// settle tells the one who waits when no message is left. w.mu must be held.
func (w *workload) settle() {
	if w.count == 0 && w.settled != nil {
		close(w.settled)
		w.settled = nil
	}
}
