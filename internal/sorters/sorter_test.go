package sorters

import (
	"reflect"
	"testing"

	"go-sort/internal/config"
)

func TestSort(t *testing.T) {
	lines := []string{"3", "1", "2"}

	cfg := &config.Config{Numeric: true}
	expected := []string{"1", "2", "3"}

	result, err := Sort(lines, cfg)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("got %v, want %v", result, expected)
	}
}

func TestSortByColumn(t *testing.T) {
	lines := []string{"a\t3", "b\t1", "c\t2"}

	cfg := &config.Config{Column: 2, Delimiter: "\t", Numeric: true}
	expected := []string{"b\t1", "c\t2", "a\t3"}

	result, err := Sort(lines, cfg)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("got %v, want %v", result, expected)
	}
}
