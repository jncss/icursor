# icursor

[![Go Reference](https://pkg.go.dev/badge/github.com/jncss/icursor.svg)](https://pkg.go.dev/github.com/jncss/icursor)
[![test](https://github.com/jncss/icursor/actions/workflows/test.yml/badge.svg)](https://github.com/jncss/icursor/actions/workflows/test.yml)

Indexed cursor for Go: iterate in order over a slice or array of structs, and
search it, by one or more fields, each ascending or descending. The original
data is not modified or reordered.

It has no dependencies outside the standard library.

## Install

```
go get github.com/jncss/icursor
```

Requires Go 1.21 or later.

## Example

```go
package main

import (
	"fmt"

	"github.com/jncss/icursor"
)

type Customer struct {
	ID   int
	Name string
	Age  int
}

func main() {
	customers := []Customer{
		{1, "John", 20},
		{2, "Simon", 50},
		{3, "James", 14},
		{4, "Andrew", 11},
		{5, "James", 60},
		{6, "Simon", 15},
	}

	// Sort by Name (ascending) and Age (descending)
	c := icursor.New(customers, "Name, Age-")

	// Print all the customers, in order
	for i := c.First(); i != -1; i = c.Next() {
		fmt.Println(customers[i].ID, customers[i].Name, customers[i].Age)
	}

	fmt.Println("----------")

	// Search for James, age 14
	if i := c.Find([]any{"James", 14}); i != -1 {
		fmt.Println("Found ID", customers[i].ID)
	}

	fmt.Println("----------")

	// Print every James: the last keys can be left out of a search
	for i := c.Find([]any{"James"}); i != -1 && customers[i].Name == "James"; i = c.Next() {
		fmt.Println(customers[i].ID, customers[i].Name, customers[i].Age)
	}
}
```

Output:

```
4 Andrew 11
5 James 60
3 James 14
1 John 20
2 Simon 50
6 Simon 15
----------
Found ID 3
----------
5 James 60
3 James 14
```

## Keys

`New` takes the key fields as a comma-separated list of names. A minus sign
after a name sorts by that field in descending order. Elements with equal keys
keep their original order.

Key fields must be exported and be integers, floats, strings, booleans or
`time.Time`, or types defined from the basic ones, such as `type Status string`.

`New` copies the key values. If the data changes, create a new cursor.

## API

| Method | Moves the cursor to | Returns |
| --- | --- | --- |
| `First()`, `Last()` | the first or last element | data index |
| `Next()`, `Prev()` | the next or previous element; does not move if there is none | data index |
| `Get()` | does not move | data index |
| `Find(key)`, `Seek(key)` | the first element that matches the key | data index |
| `SeekBefore(key)` | the last element before the key; `Next()` then gives the first match, or what follows | position |
| `SeekAfter(key)` | the first element after the key; `Prev()` then gives the last match, or what precedes | position |
| `SeekBeforeFirst()` | before the first element | -1 |
| `SeekAfterLast()` | after the last element | -1 |
| `Len()` | does not move | number of elements |

A *data index* is the index of the element in the original slice, or -1 if there
is none. A *position* is the place of the element in the sorted order: -1 is
before the first element and `Len()` is after the last. After `SeekBefore` or
`SeekAfter`, use `Get()` to get the data index.

A cursor is not safe for concurrent use.

The full documentation is on
[pkg.go.dev](https://pkg.go.dev/github.com/jncss/icursor).

## License

[MIT](LICENSE)
