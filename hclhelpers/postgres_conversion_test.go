package hclhelpers

import (
	"testing"

	"github.com/zclconf/go-cty/cty"
)

type goToPostgresTest struct {
	input    any
	expected any
}

var goToPostgresTestCases = map[string]goToPostgresTest{
	"int": {
		input: 1, expected: "1",
	},
	"float": {
		input: 1.1, expected: "1.1",
	},
	"string": {
		input: "foo", expected: "'foo'",
	},
	"string slice": {
		input: []string{"foo", "bar"}, expected: `array['foo','bar']::text[]`,
	},
	"string interface slice": {
		input: []any{"foo", "bar"}, expected: `array['foo','bar']::text[]`,
	},
	"int slice": {
		input: []int{1, 2}, expected: `array[1,2]::numeric[]`,
	},
	"int any slice": {
		input: []any{1, 2}, expected: `array[1,2]::numeric[]`,
	},
	"slice of arrays": {
		input: []any{[]int{1, 2}, []int{3, 4}}, expected: `array['[1,2]'::jsonb,'[3,4]'::jsonb]::jsonb[]`,
	},

	"map with single quote": {
		input: map[string]any{"name": "O'Brien"}, expected: `'{"name":"O''Brien"}'::jsonb`,
	},
	"slice of maps with single quote": {
		input: []any{map[string]any{"name": "O'Brien"}}, expected: `array['{"name":"O''Brien"}'::jsonb]::jsonb[]`,
	},
	"map with injection attempt": {
		input: map[string]any{"name": "'::jsonb; drop table t; --"}, expected: `'{"name":"''::jsonb; drop table t; --"}'::jsonb`,
	},

	"any slice mixed types": {
		input: []any{1, "foo"}, expected: `ERROR`,
	},
}

func TestGoToPostgres(t *testing.T) {
	for name, test := range goToPostgresTestCases {
		res, err := GoToPostgresString(test.input)
		if err != nil {
			if test.expected != "ERROR" {
				t.Errorf("Test: '%s'' FAILED : \nunexpected error %v", name, err)
			}
			continue
		}
		if test.expected == "ERROR" {
			t.Errorf("Test: '%s'' FAILED - expected error", name)
			continue
		}
		if test.expected != res {
			t.Errorf("Test: '%s'' FAILED : \nexpected:\n %v, \ngot:\n %v\n", name, test.expected, res)
		}
	}
}

func TestCtyToPostgresObjectWithSingleQuote(t *testing.T) {
	input := cty.ObjectVal(map[string]cty.Value{"name": cty.StringVal("O'Brien")})
	expected := `'{"name":"O''Brien"}'::jsonb`

	res, err := CtyToPostgresString(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != expected {
		t.Errorf("expected:\n %v\ngot:\n %v", expected, res)
	}
}
