// Package errors is a minimal stand-in for github.com/pkg/errors (Wrap/Wrapf/Cause),
// so the vendored go-dqlite code builds with the standard library only.
package errors

import (
	stderr "errors"
	"fmt"
)

func New(msg string) error            { return stderr.New(msg) }
func Is(err, target error) bool        { return stderr.Is(err, target) }
func Errorf(f string, a ...any) error { return fmt.Errorf(f, a...) }

type wrapped struct {
	msg string
	err error
}

func (w *wrapped) Error() string { return w.msg + ": " + w.err.Error() }
func (w *wrapped) Unwrap() error { return w.err }
func (w *wrapped) Cause() error  { return w.err }

func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return &wrapped{msg, err}
}

func Wrapf(err error, f string, a ...any) error { return Wrap(err, fmt.Sprintf(f, a...)) }

func Cause(err error) error {
	for {
		c, ok := err.(interface{ Cause() error })
		if !ok {
			return err
		}
		err = c.Cause()
	}
}
