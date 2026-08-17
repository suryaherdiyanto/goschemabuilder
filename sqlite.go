package goschemabuilder

type SQLiteField struct {
	dialect SchemaDialect
}

func (s *SQLiteField) Integer(name string) string {
	return name + " INTEGER"
}

func (s *SQLiteField) Text(name string) string {
	return name + " TEXT"
}

func (s *SQLiteField) Float(name string, precision uint) string {
	return name + " REAL"
}

func (s *SQLiteField) String(name string, length uint) string {
	return name + " TEXT"
}
