package goschemabuilder

import "strconv"

func Integer(dialect SchemaDialect, name string) string {
	return name + " INTEGER"
}

func String(dialect SchemaDialect, name string, length uint) string {
	if dialect == DialectPostgres || dialect == DialectMySQL {
		return name + " VARCHAR(" + strconv.Itoa(int(length)) + ")"
	}
	return name + " TEXT"
}

func Text(dialect SchemaDialect, name string) string {
	return name + " TEXT"
}

func Float(dialect SchemaDialect, name string, precision uint) string {
	if dialect == DialectPostgres {
		return name + " NUMERIC(" + strconv.Itoa(int(precision)) + ")"
	}

	if dialect == DialectMySQL {
		return name + " DECIMAL(" + strconv.Itoa(int(precision)) + ")"
	}

	return name + " REAL"
}
