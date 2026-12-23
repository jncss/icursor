package icursor

import (
	"cmp"
	"reflect"
	"time"
)

// column holds the values of one key field for all the elements.
type column interface {
	// compare compares the values of the elements i and j.
	compare(i, j int) int
	// matcher returns a function that compares the value of the element i to v.
	// It reports false if v is not of the same kind as the field.
	matcher(v any) (func(i int) int, bool)
	// value returns the value of the element i.
	value(i int) any
}

type typedColumn[T any] struct {
	values []T
	// get reads a field or a search value; it reports false if the kind of the
	// value is not the one of the column.
	get func(reflect.Value) (T, bool)
	cmp func(a, b T) int
}

func (c *typedColumn[T]) compare(i, j int) int { return c.cmp(c.values[i], c.values[j]) }

func (c *typedColumn[T]) matcher(v any) (func(i int) int, bool) {
	want, ok := c.get(reflect.ValueOf(v))
	return func(i int) int { return c.cmp(c.values[i], want) }, ok
}

func (c *typedColumn[T]) value(i int) any { return c.values[i] }

var timeType = reflect.TypeOf(time.Time{})

// newColumn reads a field of all the elements of data. It returns nil if the
// type of the field is not supported.
func newColumn(data reflect.Value, field reflect.StructField) column {
	if field.Type == timeType {
		return load(data, field, getTime, time.Time.Compare)
	}
	switch field.Type.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return load(data, field, getInt, cmp.Compare[int64])
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return load(data, field, getUint, cmp.Compare[uint64])
	case reflect.Float32:
		return load(data, field, getFloat32, cmp.Compare[float32])
	case reflect.Float64:
		return load(data, field, getFloat64, cmp.Compare[float64])
	case reflect.String:
		return load(data, field, getString, cmp.Compare[string])
	case reflect.Bool:
		return load(data, field, getBool, compareBool)
	}
	return nil
}

func load[T any](data reflect.Value, field reflect.StructField, get func(reflect.Value) (T, bool), cmp func(a, b T) int) column {
	c := &typedColumn[T]{values: make([]T, data.Len()), get: get, cmp: cmp}
	for i := range c.values {
		c.values[i], _ = get(data.Index(i).FieldByIndex(field.Index))
	}
	return c
}

func getInt(v reflect.Value) (int64, bool) {
	if !v.CanInt() {
		return 0, false
	}
	return v.Int(), true
}

func getUint(v reflect.Value) (uint64, bool) {
	if !v.CanUint() {
		return 0, false
	}
	return v.Uint(), true
}

// getFloat32 rounds float64 values, so that a search for 0.1, which is a
// float64 constant, finds a float32 field set to 0.1.
func getFloat32(v reflect.Value) (float32, bool) {
	f, ok := getFloat64(v)
	return float32(f), ok
}

func getFloat64(v reflect.Value) (float64, bool) {
	if !v.CanFloat() {
		return 0, false
	}
	return v.Float(), true
}

func getString(v reflect.Value) (string, bool) {
	return v.String(), v.Kind() == reflect.String
}

func getBool(v reflect.Value) (bool, bool) {
	if v.Kind() != reflect.Bool {
		return false, false
	}
	return v.Bool(), true
}

func getTime(v reflect.Value) (time.Time, bool) {
	if !v.IsValid() || v.Type() != timeType {
		return time.Time{}, false
	}
	return v.Interface().(time.Time), true
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}
