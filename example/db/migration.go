package db

import (
	"github.com/ivan-prykhodko/gorm-fluent-repository/example/model"
	"gorm.io/gorm"
)

type Migration struct {
	client *gorm.DB
}

func NewMigration(client *gorm.DB) *Migration {
	return &Migration{client: client}
}

func (m *Migration) CreateTables() {
	m.createTable(&model.Category{})
	m.createTable(&model.Post{})
}

func (m *Migration) Migrate() {
	m.migrate(&model.Post{})
	m.migrate(&model.Category{})
}

func (m *Migration) createTable(dst interface{}) {
	migrator := m.client.Migrator()
	if migrator.HasTable(dst) {
		return
	}

	err := migrator.CreateTable(dst)
	if err != nil {
		panic(err)
	}
}

func (m *Migration) migrate(dst interface{}) {
	migrator := m.client.Migrator()

	err := migrator.AutoMigrate(dst)
	if err != nil {
		panic(err)
	}
}
