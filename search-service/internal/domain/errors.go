package domain

import "errors"

// ErrNotFound is returned when a requested content item does not exist.
var ErrNotFound = errors.New("content not found")

// ErrInvalidParams is returned when search parameters fail validation.
var ErrInvalidParams = errors.New("invalid search parameters")
