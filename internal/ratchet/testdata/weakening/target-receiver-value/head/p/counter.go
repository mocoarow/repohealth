package p

type Counter struct {
	n int
}

func (c Counter) Inc() Counter { return Counter{n: c.n + 1} }

func (c *Counter) Value() int { return c.n }
