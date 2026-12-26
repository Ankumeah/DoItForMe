package lerr

import (
	"fmt"
	"runtime"
)

type LErr struct {
	Err  error
	Line int
	Func string
}

func (e *LErr) Error() string {
	return fmt.Sprintf("%s:%d: %v", e.Func, e.Line, e.Err)
}

func (e *LErr) Unwrap() error { return e.Err }

func New(err error) error {
	if err == nil {
		return nil
	}

	pc, _, line, ok := runtime.Caller(1)
	if !ok {
		return err
	}

	fn := runtime.FuncForPC(pc)
	name := ""
	if fn != nil {
		name = fn.Name()
	}

	return &LErr{
		Err:  err,
		Line: line,
		Func: name,
	}
}
