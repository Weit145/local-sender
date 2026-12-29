package domain

import "errors"

var (
	ErrRejected             = errors.New("connection rejected")
	ErrDuplicate            = errors.New("connection already exists")
	ErrNotFound             = errors.New("not found")
	ErrNotReady             = errors.New("not ready connect")
	ErrConnectDone          = errors.New("conect done")
	ErrAlreadyApproval      = errors.New("already approval connect")
	ErrTimout               = errors.New("timeout")
	ErrServerError          = errors.New("error server")
	ErrManagerStopped       = errors.New("manager stopped")
	ErrServerAlreadyStarted = errors.New("server already started")
	ErrValidation           = errors.New("validation failed")
	ErrDatabase             = errors.New("database error")
	ErrInvalidAddress       = errors.New("invalid address")
	ErrInvalidMessage       = errors.New("message is blank or too long")
	ErrInvalidAttachment    = errors.New("invalid attachment")
	ErrAttachmentTooLarge   = errors.New("attachment too large")
)
