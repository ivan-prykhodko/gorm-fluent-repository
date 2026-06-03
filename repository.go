package repository

import (
	"context"

	"gorm.io/gorm"
)

type Repository[T any] struct {
	Qb           *gorm.DB
	Generator    *QueryNameGenerator
	Page         uint
	ItemsPerPage uint
	IsNewSession bool
}

func NewRepository[T any](db *gorm.DB) *Repository[T] {
	return &Repository[T]{
		Qb: db.Model(new(T)),
	}
}

func (r *Repository[T]) CloneRepository() *Repository[T] {
	var generator *QueryNameGenerator
	if r.Generator == nil {
		generator = NewQueryNameGenerator()
	} else {
		generator = CloneQueryNameGenerator(r.Generator)
	}

	return &Repository[T]{
		Qb:           r.Qb.Session(&gorm.Session{}),
		Generator:    generator,
		Page:         r.Page,
		ItemsPerPage: r.ItemsPerPage,
		IsNewSession: true,
	}
}

func (r *Repository[T]) WithPaginator(page, itemsPerPage uint) (*Repository[T], error) {
	if page == 0 {
		return nil, TooSmallPageValueError
	}
	if itemsPerPage == 0 {
		return nil, TooSmallItemsPerPageValueError
	}

	return &Repository[T]{
		Qb:           r.Qb,
		Generator:    r.Generator,
		Page:         page,
		ItemsPerPage: itemsPerPage,
		IsNewSession: r.IsNewSession,
	}, nil
}

func (r *Repository[T]) PaginatorInstance(ctx context.Context) (*Paginator[T], error) {
	qb, firstResult, maxResults, err := r.paginationParams()
	if err != nil {
		return nil, err
	}

	var items []T
	result := qb.WithContext(ctx).Find(&items)
	if result.Error != nil {
		return nil, result.Error
	}

	var totalItems int64
	result = qb.Session(&gorm.Session{}).Limit(-1).Offset(-1).Count(&totalItems)
	if result.Error != nil {
		return nil, result.Error
	}

	return NewPaginator(items, firstResult, maxResults, uint(totalItems)), nil
}

func (r *Repository[T]) paginationParams() (*gorm.DB, uint, uint, error) {
	if r.Page == 0 {
		return nil, 0, 0, TooSmallPageValueError
	}
	if r.ItemsPerPage == 0 {
		return nil, 0, 0, TooSmallItemsPerPageValueError
	}

	firstResult := (r.Page - 1) * r.ItemsPerPage
	maxResults := r.ItemsPerPage

	return r.Qb.Offset(int(firstResult)).Limit(int(maxResults)), firstResult, maxResults, nil
}
