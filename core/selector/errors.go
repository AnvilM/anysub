package selector

import "fmt"

// Error is an error in an expression.
type Error struct {
	Pos int // 1-based position in characters
	Msg string
}

func (e *Error) Error() string {
	return fmt.Sprintf("position %d: %s", e.Pos, e.Msg)
}

func errorAt(pos int, format string, args ...any) error {
	return &Error{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}
