package focus

import "time"

// Session é um intervalo de tempo em que uma janela ficou focada.
type Session struct {
	Address string
	Class   string
	Title   string
	Start   time.Time
	End     time.Time

	// titulos que a janela teve durante a sessão, em ordem. O primeiro é o Title.
	Titles []TitleChange
}

// TitleChange é um título e o momento em que ele apareceu.
type TitleChange struct {
	Title string
	At    time.Time
}

func (s Session) Duration() time.Duration {
	return s.End.Sub(s.Start)
}
