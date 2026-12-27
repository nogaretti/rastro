package focus

import (
	"regexp"
	"strings"
)

var (
	// spinners que os programas de terminal poem na frente do titulo (claude code etc)
	spinner = regexp.MustCompile(`^[✳✢✶✻✽·◐◑◒◓\x{2800}-\x{28FF}]+\s+`)
	// contador de notificação das abas, ex: "(3) YouTube"
	contador = regexp.MustCompile(`^\(\d+\+?\)\s+`)
)

// CleanTitle tira do título o que muda sozinho, pra dar pra comparar e agrupar.
// No banco vai sempre o título original.
func CleanTitle(s string) string {
	s = strings.TrimSpace(s)
	s = spinner.ReplaceAllString(s, "")
	s = contador.ReplaceAllString(s, "")
	return s
}
