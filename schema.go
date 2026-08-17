package goschemabuilder

import "database/sql"

type SchemaDialect string

const (
	DialectPostgres SchemaDialect = "postgres"
	DialectSQLite   SchemaDialect = "sqlite"
	DialectMySQL    SchemaDialect = "mysql"
)

type Schema struct {
	dialect string
	sql     *sql.DB
}

func New(dialect string, sql *sql.DB) *Schema {
	return &Schema{
		dialect: dialect,
		sql:     sql,
	}
}

func (s *Schema) Table(name string) *Table {
	return &Table{
		name:   name,
		fields: []TableField{},
	}
}
