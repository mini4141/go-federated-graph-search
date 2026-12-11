package main

import "errors"

// ErrNotFound is returned when a product has no stock row.
var ErrNotFound = errors.New("product not found")
