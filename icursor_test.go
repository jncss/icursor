package icursor

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"time"
)

type status string

type base struct{ Code int }

type record struct {
	base
	N      int
	S      string
	Status status
	Tags   []string
}

// Sorted by N the data indexes are 0, 1, 2, 3, 4: three elements share N = 20.
var records = []record{
	{N: 10, S: "c", Status: "open", base: base{5}},
	{N: 20, S: "b", Status: "closed", base: base{4}},
	{N: 20, S: "a", Status: "active", base: base{3}},
	{N: 20, S: "d", Status: "zombie", base: base{2}},
	{N: 40, S: "e", Status: "new", base: base{1}},
}

func all(c *Cursor) []int64 {
	got := []int64{}
	for i := c.First(); i != -1; i = c.Next() {
		got = append(got, i)
	}
	return got
}

func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatalf("no panic, want one with %q", want)
		}
		if msg := fmt.Sprint(r); !strings.Contains(msg, want) {
			t.Fatalf("panic %q, want one with %q", msg, want)
		}
	}()
	f()
}

func TestOrder(t *testing.T) {
	tests := []struct {
		keys string
		want []int64
	}{
		{"N", []int64{0, 1, 2, 3, 4}},
		{"N-", []int64{4, 1, 2, 3, 0}}, // equal keys keep the original order
		{"N,S", []int64{0, 2, 1, 3, 4}},
		{" N- , S- ", []int64{4, 3, 1, 2, 0}},
		{"Status", []int64{2, 1, 4, 0, 3}},
		{"Code", []int64{4, 3, 2, 1, 0}}, // promoted from an embedded struct
	}
	for _, tt := range tests {
		c := New(records, tt.keys)
		if got := all(c); !slices.Equal(got, tt.want) {
			t.Errorf("%q: got %v, want %v", tt.keys, got, tt.want)
		}
		var back []int64
		for i := c.Last(); i != -1; i = c.Prev() {
			back = append(back, i)
		}
		slices.Reverse(back)
		if !slices.Equal(back, tt.want) {
			t.Errorf("%q backwards: got %v, want %v", tt.keys, back, tt.want)
		}
	}
}

func TestArray(t *testing.T) {
	c := New([3]base{{3}, {1}, {2}}, "Code")
	if got, want := all(c), []int64{1, 2, 0}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSearch(t *testing.T) {
	tests := []struct {
		name          string
		keys          string
		key           []any
		find          int64 // data index
		before, after int64 // positions
	}{
		{"first", "N", []any{10}, 0, -1, 1},
		{"duplicates", "N", []any{20}, 1, 0, 4},
		{"last", "N", []any{40}, 4, 3, 5},
		{"below all", "N", []any{5}, -1, -1, 0},
		{"between", "N", []any{15}, -1, 0, 1},
		{"above all", "N", []any{50}, -1, 4, 5},
		{"descending", "N-", []any{20}, 1, 0, 4},
		{"descending between", "N-", []any{30}, -1, 0, 1},
		{"two keys", "N,S", []any{20, "b"}, 1, 1, 3},
		{"two keys missing", "N,S", []any{20, "bb"}, -1, 2, 3},
		{"partial key", "N,S", []any{20}, 2, 0, 4},
		{"empty key", "N,S", nil, 0, -1, 5},
		{"other integer type", "N", []any{int8(20)}, 1, 0, 4},
		{"defined type", "Status", []any{status("new")}, 4, 1, 3},
		{"basic type for defined type", "Status", []any{"new"}, 4, 1, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(records, tt.keys)
			if got := c.Find(tt.key); got != tt.find || c.Get() != tt.find {
				t.Errorf("Find = %d, then Get = %d, want %d", got, c.Get(), tt.find)
			}
			if got := c.Seek(tt.key); got != tt.find {
				t.Errorf("Seek = %d, want %d", got, tt.find)
			}
			if got := c.SeekBefore(tt.key); got != tt.before {
				t.Errorf("SeekBefore = %d, want %d", got, tt.before)
			}
			if got := c.Next(); tt.find != -1 && got != tt.find {
				t.Errorf("SeekBefore, Next = %d, want %d", got, tt.find)
			}
			if got := c.SeekAfter(tt.key); got != tt.after {
				t.Errorf("SeekAfter = %d, want %d", got, tt.after)
			}
		})
	}
}

func TestEnds(t *testing.T) {
	c := New(records, "N")
	check := func(name string, got, want int64) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
	check("Get on a new cursor", c.Get(), -1)
	check("Prev on a new cursor", c.Prev(), -1)
	check("Next after a failed Prev", c.Next(), 0)
	check("Prev on the first", c.Prev(), -1)
	check("Get after it", c.Get(), 0)

	check("SeekAfterLast", c.SeekAfterLast(), -1)
	check("Get after the last", c.Get(), -1)
	check("Next after the last", c.Next(), -1)
	check("Prev after the last", c.Prev(), 4)
	check("Next on the last", c.Next(), -1)
	check("Get after it", c.Get(), 4)

	check("SeekBeforeFirst", c.SeekBeforeFirst(), -1)
	check("Next", c.Next(), 0)
}

func TestEmpty(t *testing.T) {
	for _, data := range [][]record{nil, {}} {
		c := New(data, "N,S-")
		if c.Len() != 0 {
			t.Errorf("Len = %d, want 0", c.Len())
		}
		moves := map[string]func() int64{
			"First": c.First, "Last": c.Last, "Next": c.Next, "Prev": c.Prev, "Get": c.Get,
			"SeekBeforeFirst": c.SeekBeforeFirst, "SeekAfterLast": c.SeekAfterLast,
			"Find":       func() int64 { return c.Find([]any{1}) },
			"SeekBefore": func() int64 { return c.SeekBefore([]any{1}) },
		}
		for a, first := range moves {
			for b, second := range moves {
				first()
				if got := second(); got != -1 {
					t.Errorf("%s, %s = %d, want -1", a, b, got)
				}
			}
		}
		if got := c.SeekAfter([]any{1}); got != 0 {
			t.Errorf("SeekAfter = %d, want 0", got)
		}
	}
}

func TestTypes(t *testing.T) {
	type row struct {
		Int     int
		Int8    int8
		Int16   int16
		Int32   int32
		Int64   int64
		Uint    uint
		Uint8   uint8
		Uint16  uint16
		Uint32  uint32
		Uint64  uint64
		Float32 float32
		Float64 float64
		String  string
		Bool    bool
		Time    time.Time
	}
	now := time.Now()
	rows := []row{
		{1, 1, 1, 1, 1, 1, 1, 1, 1, math.MaxUint64, 0.1, 0.1, "b", true, now},
		{-1, -1, -1, -1, math.MinInt64, 0, 0, 0, 0, 0, -0.1, math.Inf(-1), "a", false, now.Add(-time.Hour)},
	}
	keys := map[string]any{
		"Int": 1, "Int8": int8(1), "Int16": int16(1), "Int32": int32(1), "Int64": int64(1),
		"Uint": uint(1), "Uint8": uint8(1), "Uint16": uint16(1), "Uint32": uint32(1), "Uint64": uint64(math.MaxUint64),
		"Float32": 0.1, "Float64": 0.1, "String": "b", "Bool": true,
		"Time": now.UTC().Round(0), // the same instant, but not == to now
	}
	for name, key := range keys {
		c := New(rows, name)
		if got, want := all(c), []int64{1, 0}; !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
		if got := c.Find([]any{key}); got != 0 {
			t.Errorf("%s: Find(%v) = %d, want 0", name, key, got)
		}
		if got, want := all(New(rows, name+"-")), []int64{0, 1}; !slices.Equal(got, want) {
			t.Errorf("%s-: got %v, want %v", name, got, want)
		}
		mustPanic(t, "cannot search key", func() { c.Find([]any{nil}) })
		mustPanic(t, "cannot search key", func() { c.Find([]any{struct{}{}}) })
	}
}

func TestPanics(t *testing.T) {
	mustPanic(t, "slice or array of structs", func() { New(nil, "N") })
	mustPanic(t, "slice or array of structs", func() { New(records[0], "N") })
	mustPanic(t, "slice or array of structs", func() { New([]int{1}, "N") })
	mustPanic(t, `"Missing" is not a field`, func() { New(records, "N,Missing") })
	mustPanic(t, `"" is not a field`, func() { New(records, "") })
	mustPanic(t, `"base" is not an exported field`, func() { New(records, "base") })
	mustPanic(t, `"Tags" has unsupported type []string`, func() { New(records, "Tags") })
	mustPanic(t, "2 values", func() { New(records, "N").Find([]any{1, 2}) })
	mustPanic(t, `key "N" with a value of type string`, func() { New(records, "N").Find([]any{"1"}) })
}

// TestSnapshot checks that the cursor neither reorders the data nor sees later
// changes to it.
func TestSnapshot(t *testing.T) {
	data := []base{{3}, {1}, {2}}
	c := New(data, "Code")
	if !slices.Equal(data, []base{{3}, {1}, {2}}) {
		t.Fatalf("data reordered: %v", data)
	}
	data[0].Code = 0
	if got := c.Find([]any{3}); got != 0 {
		t.Errorf("Find = %d, want 0", got)
	}
}

// TestRandom compares the searches with a linear scan.
func TestRandom(t *testing.T) {
	type pair struct{ A, B int }
	rnd := rand.New(rand.NewSource(1))
	for round := 0; round < 200; round++ {
		data := make([]pair, rnd.Intn(40))
		for i := range data {
			data[i] = pair{rnd.Intn(6), rnd.Intn(6)}
		}
		c := New(data, "A,B-")
		for a := -1; a <= 6; a++ {
			for b := -1; b <= 6; b++ {
				less, equal := 0, 0
				first := int64(-1)
				for i, p := range data {
					switch {
					case p.A == a && p.B == b:
						equal++
						if first == -1 {
							first = int64(i)
						}
					case p.A < a || p.A == a && p.B > b:
						less++
					}
				}
				key := []any{a, b}
				if got := c.Find(key); got != first {
					t.Fatalf("%v: Find(%v) = %d, want %d", data, key, got, first)
				}
				if got, want := c.SeekBefore(key), int64(less-1); got != want {
					t.Fatalf("%v: SeekBefore(%v) = %d, want %d", data, key, got, want)
				}
				if got, want := c.SeekAfter(key), int64(less+equal); got != want {
					t.Fatalf("%v: SeekAfter(%v) = %d, want %d", data, key, got, want)
				}
			}
		}
	}
}

type benchRow struct {
	ID   int
	Name string
}

func benchData(n int) []benchRow {
	rnd := rand.New(rand.NewSource(1))
	data := make([]benchRow, n)
	for i := range data {
		name := make([]byte, 10)
		for j := range name {
			name[j] = byte('a' + rnd.Intn(26))
		}
		data[i] = benchRow{i, string(name)}
	}
	return data
}

func BenchmarkNew(b *testing.B) {
	data := benchData(100_000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		New(data, "Name,ID")
	}
}

func BenchmarkFind(b *testing.B) {
	data := benchData(100_000)
	c := New(data, "Name,ID")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		row := data[i%len(data)]
		c.Find([]any{row.Name, row.ID})
	}
}
