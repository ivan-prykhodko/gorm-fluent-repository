package main

import (
	"github.com/ivan-prykhodko/gorm-fluent-repository/example/db"
)

func main() {
	client, err := db.NewClient()
	if err != nil {
		panic(err)
	}

	m := db.NewMigration(client)
	m.CreateTables()
	m.Migrate()
}
