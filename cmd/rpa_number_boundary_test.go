package cmd

import (
	"encoding/json"
	"testing"
)

func TestEditorNumberBoundary(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		valid bool
	}{
		{`{"steps":[{"value":9007199254740993}]}`, false},
		{`{"steps":[{"value":"9007199254740993"}]}`, true},
		{`{"steps":[{"value":-9007199254740992}]}`, false},
		{`{"value":9.007199254740993e15}`, false},
		{`{"value":9007199254740991,"ratio":0.125}`, true},
		{`{"value":1}{}`, false}, {`null`, false}, {`[]`, false},
	} {
		var params map[string]any
		err := json.Unmarshal([]byte(tc.raw), &params)
		ok := err == nil && params != nil && safeEditorNumbers(params)
		if ok != tc.valid {
			t.Errorf("%s: accepted=%v", tc.raw, ok)
		}
	}
}

func TestEditorRoundedInteger(t *testing.T) {
	for _, value := range []string{"1.0000000000000001", "0.99999999999999999", "-9007199254740990.9", "10000000000000001e-16", "1e-400", "1e-999999999999999"} {
		if checkEditorKeys(`{"params":{"ops":[{"branch":`+value+`}]}}`) == nil {
			t.Errorf("accepted rounded number %s", value)
		}
	}
	for _, value := range []string{"1.0", "10e-1", "0.0100E+2", "-0.00e-500", "0.125", "1e-300", "9007199254740991.00", `"9007199254740993"`} {
		if err := checkEditorKeys(`{"value":` + value + `}`); err != nil {
			t.Errorf("rejected exact or fractional input %s: %v", value, err)
		}
	}
}
