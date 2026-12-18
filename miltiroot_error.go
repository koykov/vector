package vector

import "fmt"

type MultirootError struct {
	root, start, off int
	err              error
}

func NewMultirootError(root, start, off int, err error) error {
	return MultirootError{
		root:  root,
		start: start,
		off:   off,
		err:   err,
	}
}

func (e MultirootError) Error() string {
	return fmt.Sprintf("root %d at offset %d failed at offset %d: %v", e.root, e.start, e.off, e.err)
}

func (e MultirootError) Unwrap() error { return e.err }

func (e MultirootError) RootIndex() int { return e.root }

func (e MultirootError) StartOffset() int { return e.start }

func (e MultirootError) ErrorOffset() int { return e.off }
