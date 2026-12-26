package focus

import "time"

// Session é um intervalo de tempo em que uma janela ficou focada.
type Session struct {
	Address string
	Class   string
	Title   string
	Start   time.Time
	End     time.Time
}

func (s Session) Duration() time.Duration {
	return s.End.Sub(s.Start)
}
