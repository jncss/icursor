// Package icursor provides an ordered, searchable cursor over a slice or array
// of structs.
//
// A [Cursor] sorts the elements by one or more fields, each ascending or
// descending, without modifying or reordering the original data. It can then
// be moved forwards and backwards, or positioned with a binary search:
//
//	c := icursor.New(customers, "Name, Age-")
//	for i := c.First(); i != -1; i = c.Next() {
//		fmt.Println(customers[i])
//	}
//
// # Key fields
//
// Key fields must be exported and be integers, floats, strings, booleans
// (false sorts before true) or [time.Time]. Types defined from the basic ones,
// such as "type Status string", are supported too.
//
// The cursor keeps its own copy of the key values, taken by [New]. Later
// changes to the data are not seen; create a new cursor to index them.
//
// # Search keys
//
// Methods that search take one value for each key field, in the order given to
// [New]. Trailing values can be left out: with the keys "Name, Age", the search
// key []any{"James"} matches every James, whatever their age.
//
// A value must be of the same kind as its field: any signed integer type for a
// signed integer field, any unsigned integer type for an unsigned one, any
// float type for a float, and so on. Searching with a value of another kind, or
// with more values than key fields, panics.
//
// # Data indexes and positions
//
// Most methods return a data index: the index of the element in the original
// slice, or -1 if there is none. [Cursor.SeekBefore] and [Cursor.SeekAfter]
// return a position instead: the place of the element in the sorted order.
package icursor

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// Cursor is an ordered view of a slice or array of structs, with a current
// position. Create it with [New].
//
// A Cursor is not safe for concurrent use, because even the methods that only
// search move it.
type Cursor struct {
	keys  []key
	order []int // data indexes, in sorted order
	curr  int   // position in order: -1 is before the first, len(order) after the last
}

// key is one of the fields that the cursor is sorted by.
type key struct {
	name string
	desc bool
	col  column
}

// New returns a cursor over data, which must be a slice or array of structs,
// sorted by keys: a comma-separated list of field names. A field name followed
// by a minus sign is sorted in descending order. Elements with equal keys keep
// their original order.
//
// The cursor starts before the first element.
//
// New panics if data is not a slice or array of structs, or if a key is not the
// name of an exported field of a supported type.
func New(data any, keys string) *Cursor {
	rv := reflect.ValueOf(data)
	if k := rv.Kind(); k != reflect.Slice && k != reflect.Array {
		panic(fmt.Sprintf("icursor: data must be a slice or array of structs, not %T", data))
	}
	elem := rv.Type().Elem()
	if elem.Kind() != reflect.Struct {
		panic(fmt.Sprintf("icursor: data must be a slice or array of structs, not %T", data))
	}

	c := &Cursor{curr: -1}
	for _, name := range strings.Split(keys, ",") {
		name, desc := strings.CutSuffix(strings.TrimSpace(name), "-")
		field, ok := elem.FieldByName(name)
		if !ok {
			panic(fmt.Sprintf("icursor: key %q is not a field of %v", name, elem))
		}
		if !field.IsExported() {
			panic(fmt.Sprintf("icursor: key %q is not an exported field of %v", name, elem))
		}
		col := newColumn(rv, field)
		if col == nil {
			panic(fmt.Sprintf("icursor: key %q has unsupported type %v", name, field.Type))
		}
		c.keys = append(c.keys, key{name: name, desc: desc, col: col})
	}

	c.order = make([]int, rv.Len())
	for i := range c.order {
		c.order[i] = i
	}
	slices.SortStableFunc(c.order, c.compare)
	return c
}

// compare compares the elements with data indexes i and j in cursor order.
func (c *Cursor) compare(i, j int) int {
	for _, k := range c.keys {
		if r := k.col.compare(i, j); r != 0 {
			if k.desc {
				return -r
			}
			return r
		}
	}
	return 0
}

// matcher returns a function that compares the element with data index i to the
// search key, in cursor order. Only the fields present in the key count.
func (c *Cursor) matcher(search []any) func(i int) int {
	if len(search) > len(c.keys) {
		panic(fmt.Sprintf("icursor: search key has %d values, but the cursor has %d keys", len(search), len(c.keys)))
	}
	cmps := make([]func(int) int, len(search))
	for n, v := range search {
		cmp, ok := c.keys[n].col.matcher(v)
		if !ok {
			panic(fmt.Sprintf("icursor: cannot search key %q with a value of type %T", c.keys[n].name, v))
		}
		cmps[n] = cmp
	}
	return func(i int) int {
		for n, cmp := range cmps {
			if r := cmp(i); r != 0 {
				if c.keys[n].desc {
					return -r
				}
				return r
			}
		}
		return 0
	}
}

// Len returns the number of elements in the cursor.
func (c *Cursor) Len() int {
	return len(c.order)
}

// Println prints the key values and the data index of every element, in order.
// It is meant for debugging.
func (c *Cursor) Println() {
	values := make([]any, len(c.keys))
	for _, i := range c.order {
		for n, k := range c.keys {
			values[n] = k.col.value(i)
		}
		fmt.Println(values, i)
	}
}

// Get returns the data index of the current element, or -1 if the cursor is
// before the first element or after the last.
func (c *Cursor) Get() int64 {
	if c.curr < 0 || c.curr >= len(c.order) {
		return -1
	}
	return int64(c.order[c.curr])
}

// Next moves the cursor to the next element and returns its data index. If
// there is no next element it returns -1 and does not move the cursor.
func (c *Cursor) Next() int64 {
	if c.curr >= len(c.order)-1 {
		return -1
	}
	c.curr++
	return c.Get()
}

// Prev moves the cursor to the previous element and returns its data index. If
// there is no previous element it returns -1 and does not move the cursor.
func (c *Cursor) Prev() int64 {
	if c.curr <= 0 {
		return -1
	}
	c.curr--
	return c.Get()
}

// First moves the cursor to the first element and returns its data index, or -1
// if the cursor is empty.
func (c *Cursor) First() int64 {
	c.curr = 0
	return c.Get()
}

// Last moves the cursor to the last element and returns its data index, or -1
// if the cursor is empty.
func (c *Cursor) Last() int64 {
	c.curr = len(c.order) - 1
	return c.Get()
}

// Find moves the cursor to the first element that matches the search key and
// returns its data index. If none matches it returns -1 and leaves the cursor
// before the first element.
func (c *Cursor) Find(key []any) int64 {
	match := c.matcher(key)
	pos := sort.Search(len(c.order), func(p int) bool { return match(c.order[p]) >= 0 })
	if pos == len(c.order) || match(c.order[pos]) != 0 {
		c.curr = -1
		return -1
	}
	c.curr = pos
	return c.Get()
}

// Seek is the same as [Cursor.Find].
func (c *Cursor) Seek(key []any) int64 {
	return c.Find(key)
}

// SeekBefore moves the cursor to the last element that sorts before the search
// key, so that [Cursor.Next] returns the first element that matches the key or
// sorts after it.
//
// It returns the new position of the cursor, not a data index; use [Cursor.Get]
// for that. The position is -1 if no element sorts before the key.
func (c *Cursor) SeekBefore(key []any) int64 {
	match := c.matcher(key)
	c.curr = sort.Search(len(c.order), func(p int) bool { return match(c.order[p]) >= 0 }) - 1
	return int64(c.curr)
}

// SeekAfter moves the cursor to the first element that sorts after the search
// key, so that [Cursor.Prev] returns the last element that matches the key or
// sorts before it.
//
// It returns the new position of the cursor, not a data index; use [Cursor.Get]
// for that. The position is [Cursor.Len] if no element sorts after the key.
func (c *Cursor) SeekAfter(key []any) int64 {
	match := c.matcher(key)
	c.curr = sort.Search(len(c.order), func(p int) bool { return match(c.order[p]) > 0 })
	return int64(c.curr)
}

// SeekBeforeFirst moves the cursor before the first element, so that
// [Cursor.Next] returns the first one. It always returns -1.
func (c *Cursor) SeekBeforeFirst() int64 {
	c.curr = -1
	return -1
}

// SeekAfterLast moves the cursor after the last element, so that [Cursor.Prev]
// returns the last one. It always returns -1.
func (c *Cursor) SeekAfterLast() int64 {
	c.curr = len(c.order)
	return -1
}
