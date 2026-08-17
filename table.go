package goschemabuilder

type FieldBuilder interface {
	Integer(name string) string
	Text(name string) string
	Float(name string, precision uint) string
	String(name string, length uint) string
}

type FieldAttributeBuilder interface {
	PrimaryKey() FieldAttributeBuilder
	AutoIncrement() FieldAttributeBuilder
	NotNull() FieldAttributeBuilder
	Index() FieldAttributeBuilder
	Default(value interface{}) FieldAttributeBuilder
}

type TableField struct {
	name            string
	fieldType       string
	isPrimaryKey    bool
	isAutoIncrement bool
	isNotNull       bool
	isIndex         bool
	defaultValue    interface{}
}

type ForeignKey struct {
	fieldName      string
	referenceTable string
	referenceField string
}

type Table struct {
	name        string
	fields      []TableField
	foreignKeys []ForeignKey
}

func (t *Table) Create(fn func(builder FieldBuilder) []TableField) *Table {
	t.fields = fn(nil) // Replace 'nil' with an actual FieldBuilder implementation when available
	return t
}
