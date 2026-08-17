package goschemabuilder

import "testing"

func TestIntegerField(t *testing.T) {
	tests := []struct {
		name    string
		dialect SchemaDialect
		field   string
		want    string
	}{
		{"sqlite", DialectSQLite, "age", "age INTEGER"},
		{"mysql", DialectMySQL, "age", "age INTEGER"},
		{"postgres", DialectPostgres, "age", "age INTEGER"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Integer(tt.dialect, tt.field)
			if got != tt.want {
				t.Errorf("Integer(%q, %q) = %q, want %q", tt.dialect, tt.field, got, tt.want)
			}
		})
	}
}

func TestStringField(t *testing.T) {
	tests := []struct {
		name    string
		dialect SchemaDialect
		field   string
		length  uint
		want    string
	}{
		{"sqlite", DialectSQLite, "name", 255, "name TEXT"},
		{"mysql", DialectMySQL, "name", 255, "name VARCHAR(255)"},
		{"postgres", DialectPostgres, "name", 255, "name VARCHAR(255)"},
		{"mysql short length", DialectMySQL, "code", 10, "code VARCHAR(10)"},
		{"postgres short length", DialectPostgres, "code", 10, "code VARCHAR(10)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := String(tt.dialect, tt.field, tt.length)
			if got != tt.want {
				t.Errorf("String(%q, %q, %d) = %q, want %q", tt.dialect, tt.field, tt.length, got, tt.want)
			}
		})
	}
}

func TestTextField(t *testing.T) {
	tests := []struct {
		name    string
		dialect SchemaDialect
		field   string
		want    string
	}{
		{"sqlite", DialectSQLite, "body", "body TEXT"},
		{"mysql", DialectMySQL, "body", "body TEXT"},
		{"postgres", DialectPostgres, "body", "body TEXT"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Text(tt.dialect, tt.field)
			if got != tt.want {
				t.Errorf("Text(%q, %q) = %q, want %q", tt.dialect, tt.field, got, tt.want)
			}
		})
	}
}

func TestFloatField(t *testing.T) {
	tests := []struct {
		name      string
		dialect   SchemaDialect
		field     string
		precision uint
		want      string
	}{
		{"sqlite", DialectSQLite, "price", 10, "price REAL"},
		{"mysql", DialectMySQL, "price", 10, "price DECIMAL(10)"},
		{"postgres", DialectPostgres, "price", 10, "price NUMERIC(10)"},
		{"mysql short precision", DialectMySQL, "score", 5, "score DECIMAL(5)"},
		{"postgres short precision", DialectPostgres, "score", 5, "score NUMERIC(5)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Float(tt.dialect, tt.field, tt.precision)
			if got != tt.want {
				t.Errorf("Float(%q, %q, %d) = %q, want %q", tt.dialect, tt.field, tt.precision, got, tt.want)
			}
		})
	}
}
