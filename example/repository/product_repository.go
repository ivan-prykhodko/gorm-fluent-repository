package repository

import (
	"context"
	"errors"

	"github.com/ivan-prykhodko/gorm-fluent-repository"
	"github.com/ivan-prykhodko/gorm-fluent-repository/example/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PostRepository interface {
	FindById(ctx context.Context, id int64) (*model.Post, error)
	FindOne(ctx context.Context) (*model.Post, error)
	Iterator(ctx context.Context) ([]model.Post, error)
	OnlyOne() PostRepository
	WithId(id int64) PostRepository
	WithCategoryId(id int64) PostRepository
	WithTitleFirst() PostRepository
	WithTitleLast() PostRepository
	IncludeCategory() PostRepository
	WithPaginator(page, itemsPerPage uint) (PostRepository, error)
	Paginator(ctx context.Context) (*repository.Paginator[model.Post], error)
}

type postRepository struct {
	*repository.RepositoryG[model.Post]
}

func NewPostRepository(db *gorm.DB) PostRepository {
	rr := repository.NewRepositoryG[model.Post](db)
	return (*postRepository).createWithRepository(nil, rr)
}

func (r *postRepository) FindById(ctx context.Context, id int64) (*model.Post, error) {
	return r.WithId(id).
		FindOne(ctx)
}

func (r *postRepository) FindOne(ctx context.Context) (*model.Post, error) {
	product, err := r.RepositoryG.Chain().Take(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, repository.NotFoundError
	}
	return &product, nil
}

func (r *postRepository) Iterator(ctx context.Context) ([]model.Post, error) {
	return r.RepositoryG.Chain().Find(ctx)
}

func (r *postRepository) OnlyOne() PostRepository {
	return r.filter(func(c gorm.ChainInterface[model.Post], generator *repository.QueryNameGenerator) gorm.ChainInterface[model.Post] {
		return c.Limit(1)
	})
}

func (r *postRepository) WithId(id int64) PostRepository {
	return r.filter(func(c gorm.ChainInterface[model.Post], generator *repository.QueryNameGenerator) gorm.ChainInterface[model.Post] {
		return c.Where("posts.id = ?", id)
	})
}

func (r *postRepository) WithCategoryId(id int64) PostRepository {
	return r.filter(func(c gorm.ChainInterface[model.Post], generator *repository.QueryNameGenerator) gorm.ChainInterface[model.Post] {
		return c.Where("posts.category_id = ?", id)
	})
}

func (r *postRepository) WithTitleFirst() PostRepository {
	return r.filter(func(c gorm.ChainInterface[model.Post], generator *repository.QueryNameGenerator) gorm.ChainInterface[model.Post] {
		return c.Order("posts.title asc")
	})
}

func (r *postRepository) WithTitleLast() PostRepository {
	return r.filter(func(c gorm.ChainInterface[model.Post], generator *repository.QueryNameGenerator) gorm.ChainInterface[model.Post] {
		return c.Order("posts.title desc")
	})
}

func (r *postRepository) IncludeCategory() PostRepository {
	return r.filter(func(c gorm.ChainInterface[model.Post], generator *repository.QueryNameGenerator) gorm.ChainInterface[model.Post] {
		return c.Joins(clause.Has("Category"), nil)
	})
}

func (r *postRepository) WithPaginator(page, itemsPerPage uint) (PostRepository, error) {
	rr, err := r.RepositoryG.WithPaginator(page, itemsPerPage)
	if err != nil {
		return nil, err
	}
	return r.createWithRepository(rr), nil
}

func (r *postRepository) Paginator(ctx context.Context) (*repository.Paginator[model.Post], error) {
	return r.RepositoryG.PaginatorInstance(ctx)
}

func (r *postRepository) newSession() *postRepository {
	if !r.IsNewSession {
		rr := r.RepositoryG.CloneRepository()
		return r.createWithRepository(rr)
	}
	return r
}

func (r *postRepository) filter(f repository.FilterFunc[model.Post]) *postRepository {
	nr := r.newSession()
	nr.RepositoryG.Ch = f(nr.RepositoryG.Chain(), nr.RepositoryG.Generator)
	return nr
}

func (r *postRepository) createWithRepository(rr *repository.RepositoryG[model.Post]) *postRepository {
	return &postRepository{
		RepositoryG: rr,
	}
}
