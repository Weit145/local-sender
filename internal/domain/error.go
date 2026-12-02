package domain

import "errors"

var (
	ErrRejected        = errors.New("connection rejected")
	ErrDuplicate       = errors.New("connection already exists")
	ErrNotFound        = errors.New("not found")
	ErrNotReady        = errors.New("not ready connect")
	ErrConnectDone     = errors.New("conect done")
	ErrAlreadyApproval = errors.New("already approval connect")
)
