package repository

import "errors"

var (
	NotFoundError                  = errors.New("record not found")
	TooSmallPageValueError         = errors.New("page must be greater than zero")
	TooSmallItemsPerPageValueError = errors.New("itemsPerPage must be greater than zero")
)
