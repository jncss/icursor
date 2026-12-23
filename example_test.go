package icursor_test

import (
	"fmt"

	"github.com/jncss/icursor"
)

type Customer struct {
	ID   int
	Name string
	Age  int
}

var customers = []Customer{
	{1, "John", 20},
	{2, "Simon", 50},
	{3, "James", 14},
	{4, "Andrew", 11},
	{5, "James", 60},
	{6, "Simon", 15},
}

func Example() {
	// Sort by Name (ascending) and Age (descending).
	c := icursor.New(customers, "Name, Age-")

	for i := c.First(); i != -1; i = c.Next() {
		fmt.Println(customers[i].Name, customers[i].Age)
	}
	// Output:
	// Andrew 11
	// James 60
	// James 14
	// John 20
	// Simon 50
	// Simon 15
}

func ExampleCursor_Find() {
	c := icursor.New(customers, "Name, Age-")

	if i := c.Find([]any{"James", 14}); i != -1 {
		fmt.Println("found ID", customers[i].ID)
	}
	if c.Find([]any{"James", 15}) == -1 {
		fmt.Println("not found")
	}
	// Output:
	// found ID 3
	// not found
}

// With only the first key, Find goes to the first of all the elements that
// match it.
func ExampleCursor_Find_partialKey() {
	c := icursor.New(customers, "Name, Age-")

	for i := c.Find([]any{"James"}); i != -1 && customers[i].Name == "James"; i = c.Next() {
		fmt.Println(customers[i].Name, customers[i].Age)
	}
	// Output:
	// James 60
	// James 14
}

// SeekBefore allows iterating from a key that may not exist.
func ExampleCursor_SeekBefore() {
	c := icursor.New(customers, "Age")

	c.SeekBefore([]any{18})
	for i := c.Next(); i != -1; i = c.Next() {
		fmt.Println(customers[i].Name, customers[i].Age)
	}
	// Output:
	// John 20
	// Simon 50
	// James 60
}
