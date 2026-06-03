package repository

import (
	"math"
)

type Paginator[T any] struct {
	items       []T
	firstResult uint
	maxResults  uint
	totalItems  uint
}

func NewPaginator[T any](items []T, firstResult, maxResults, totalItems uint) *Paginator[T] {
	return &Paginator[T]{
		items:       items,
		firstResult: firstResult,
		maxResults:  maxResults,
		totalItems:  totalItems,
	}
}

func (p *Paginator[T]) ItemsPerPage() uint {
	return p.maxResults
}

func (p *Paginator[T]) CurrentPage() uint {
	return 1 + uint(math.Floor(float64(p.firstResult/p.maxResults)))
}

func (p *Paginator[T]) LastPage() uint {
	if n := uint(math.Ceil(float64(p.TotalItems() / p.maxResults))); n > 0 {
		return n
	}
	return 1
}

// TotalItems returns total number of items for a query builder
func (p *Paginator[T]) TotalItems() uint {
	return p.totalItems
}

// Count returns the number of items for the current page
func (p *Paginator[T]) Count() uint {
	return uint(len(p.items))
}

func (p *Paginator[T]) Iterator() []T {
	return p.items
}
