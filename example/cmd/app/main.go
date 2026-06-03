package main

import (
	"context"
	"fmt"

	"github.com/ivan-prykhodko/gorm-fluent-repository/example/db"
	"github.com/ivan-prykhodko/gorm-fluent-repository/example/model"
	"github.com/ivan-prykhodko/gorm-fluent-repository/example/repository"
	"gorm.io/gorm"
)

func main() {
	client, err := db.NewClient()
	if err != nil {
		panic(err)
	}

	fixtures(client)

	repo := repository.NewPostRepository(client)

	post2, err := repo.FindById(context.Background(), 2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Post 2: %+v\n", post2)

	posts, err := repo.
		WithCategoryId(1).
		IncludeCategory().
		WithTitleFirst().
		Iterator(context.Background())
	if err != nil {
		panic(err)
	}
	for _, post := range posts {
		fmt.Printf("Post: %+v\n", post)
	}
}

func fixtures(client *gorm.DB) {
	tx := client.Exec("truncate table categories cascade")
	if tx.Error != nil {
		panic(tx.Error)
	}

	categories := []model.Category{
		{ID: 1, Name: "Category 1"},
		{ID: 2, Name: "Category 2"},
		{ID: 3, Name: "Category 3"},
	}
	client.Create(&categories)

	tx = client.Exec("truncate table posts cascade")
	if tx.Error != nil {
		panic(tx.Error)
	}

	categoryId := int64(1)

	posts := []model.Post{
		{ID: 1, CategoryID: &categoryId, Title: "Post 1", Content: "Post 1 content"},
		{ID: 2, CategoryID: &categoryId, Title: "Post 2", Content: "Post 2 content"},
		{ID: 3, Title: "Post 3", Content: "Post 3 content"},
	}
	client.Create(&posts)
}
