package counter

import "sync/atomic"

type Count struct {
	Value int64
}

func (c *Count) Increment() {
	atomic.AddInt64(&c.Value, 1)
}

func (c *Count) Get() int {
	return int(atomic.LoadInt64(&c.Value))
}
