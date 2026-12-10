package storage

import "errors"

var (
	ErrInvalidRef              = errors.New("invalid storage reference")
	ErrInvalidPath             = errors.New("invalid storage path")
	ErrDiskNotFound            = errors.New("storage disk not found")
	ErrDriverNotFound          = errors.New("storage driver not found")
	ErrNotFound                = errors.New("storage object not found")
	ErrNotEmpty                = errors.New("storage object not empty")
	ErrAlreadyExists           = errors.New("storage object already exists")
	ErrURLUnsupported          = errors.New("storage url unsupported")
	ErrTemporaryURLUnsupported = errors.New("storage temporary url unsupported")
)
