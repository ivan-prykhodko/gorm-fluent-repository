package repository

import (
	"context"

	"gorm.io/gorm"
)

type RepositoryG[T any] struct {
	I            gorm.Interface[T]
	Ch           gorm.ChainInterface[T]
	Generator    *QueryNameGenerator
	Page         uint
	ItemsPerPage uint
	IsNewSession bool
}

func NewRepositoryG[T any](db *gorm.DB) *RepositoryG[T] {
	return &RepositoryG[T]{
		I: gorm.G[T](db),
	}
}

func (r *RepositoryG[T]) CloneRepository() *RepositoryG[T] {
	var generator *QueryNameGenerator
	if r.Generator == nil {
		generator = NewQueryNameGenerator()
	} else {
		generator = CloneQueryNameGenerator(r.Generator)
	}

	return &RepositoryG[T]{
		I:            r.I,
		Ch:           r.Ch,
		Generator:    generator,
		Page:         r.Page,
		ItemsPerPage: r.ItemsPerPage,
		IsNewSession: true,
	}
}

func (r *RepositoryG[T]) Chain() gorm.ChainInterface[T] {
	if r.Ch == nil {
		// TODO: come up with better solution
		r.Ch = r.I.Limit(-1)
	}
	return r.Ch
}

func (r *RepositoryG[T]) WithPaginator(page, itemsPerPage uint) (*RepositoryG[T], error) {
	if page == 0 {
		return nil, TooSmallPageValueError
	}
	if itemsPerPage == 0 {
		return nil, TooSmallItemsPerPageValueError
	}

	return &RepositoryG[T]{
		I:            r.I,
		Ch:           r.Ch,
		Generator:    r.Generator,
		Page:         page,
		ItemsPerPage: itemsPerPage,
		IsNewSession: r.IsNewSession,
	}, nil
}

func (r *RepositoryG[T]) PaginatorInstance(ctx context.Context) (*Paginator[T], error) {
	ci, firstResult, maxResults, err := r.paginationParams()
	if err != nil {
		return nil, err
	}

	items, err := ci.Find(ctx)
	if err != nil {
		return nil, err
	}

	totalItems, err := ci.Limit(-1).Offset(-1).Count(ctx, "")
	if err != nil {
		return nil, err
	}

	return NewPaginator(items, firstResult, maxResults, uint(totalItems)), nil
}

func (r *RepositoryG[T]) paginationParams() (gorm.ChainInterface[T], uint, uint, error) {
	if r.Page == 0 {
		return nil, 0, 0, TooSmallPageValueError
	}
	if r.ItemsPerPage == 0 {
		return nil, 0, 0, TooSmallItemsPerPageValueError
	}

	firstResult := (r.Page - 1) * r.ItemsPerPage
	maxResults := r.ItemsPerPage

	return r.Ch.Offset(int(firstResult)).Limit(int(maxResults)), firstResult, maxResults, nil
}

type FilterFunc[T any] func(c gorm.ChainInterface[T], generator *QueryNameGenerator) gorm.ChainInterface[T]
