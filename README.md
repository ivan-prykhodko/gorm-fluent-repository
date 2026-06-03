# GORM Fluent Abstract Repository

A fluent repository pattern wrapper for GORM. This package provides a clean, chainable interface for building database queries while maintaining type safety and separation of concerns.

Use an abstract generic repository (`RepositoryG[T]` or `Repository[T]`) that can be extended to create domain-specific repositories with a fluent API.

Key features:
- **Fluent API**: Chainable methods for building queries (filters, ordering, joins).
- **Generics**: Type-safe repository implementation.
- **Pagination**: Built-in support for paginated results.
- **Clean Architecture**: Encourages separation between data access and business logic.

## Usage Example

### Defining a Repository

```go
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
    return &postRepository{RepositoryG: rr}
}
```

### Fluent Querying

```go
repo := NewPostRepository(db)
posts, err := repo.
    WithCategoryId(1).
    IncludeCategory().
    WithTitleFirst().
    Iterator(ctx)
```

## License

See [LICENSE](LICENSE) for details.
