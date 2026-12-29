package params

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestValidParams(t *testing.T) {
	tests := []Param{
		{Int32, int32(42), "0"},
		{Int64, int64(42), "0"},
		{String, "#hi", "0"},
		{Datetime, time.Now(), "0"},
		{Timestamp, time.Now(), "0"},
		{Datetime, "2026-12-14", "0"},
		{Timestamp, "2006-01-02 15:04:05", "0"},
		{JSON, `42`, "0"},
		{JSON, `"hi"`, "0"},
		{JSON, `["hi"]`, "0"},
		{JSON, `["hi", 42]`, "0"},
		{JSON, `{"hi": 42}`, "0"},
		{JSON, `{"hi": ["hi", 42]}`, "0"},
		{JSON, []byte{34, 104, 105, 34}, "0"},
		{JSON, []string{"hi", "bye"}, "0"},
	}

	for _, tt := range tests {
		if ok, err := Validate(tt); !ok {
			t.Error("did not validate: ", tt.Value)
			t.Error(err)
			return
		}
	}
}

func TestInvalidParams(t *testing.T) {
	tests := []Param{
		{Datetime, "2026-12-32", "0"},
		{Timestamp, "2006-01-02 25:04:05", "0"},
		// 2026-12-29 This is a valid JSON value now
		// that additional int sizes are handled.
		// {JSON, 42, "0"},
		{JSON, `hi`, "0"},
		{JSON, `"hi`, "0"},
		{JSON, `hi"`, "0"},
		{JSON, `'hi`, "0"},
		{JSON, `hi'`, "0"},
		{JSON, `'hi'`, "0"},
		{JSON, `["hi]`, "0"},
		{JSON, `[hi", 42]`, "0"},
		{JSON, `{"hi": #0x42}`, "0"},
		{JSON, `{"hi": [hi", 42]}`, "0"},
		{1024, `{"hi": [hi", 42]}`, "0"},
		{JSON, []byte{22, 68, 69, 22}, "0"},
	}

	for ndx, tt := range tests {
		if ok, _ := Validate(tt); ok {
			t.Error("should not validate: ndx ", ndx, " value ", tt.Value)
			return
		}
	}
}

func TestSubst(t *testing.T) {
	tagFun = func() string {
		return "x"
	}
	tests := []struct {
		params   []Param
		sql      string
		expected string
	}{
		{
			[]Param{{JSON, float64(42), "num"}},
			"SELECT :num",
			`SELECT 42`,
		},
		{
			[]Param{{Int64, 42, "bob"}},
			"SELECT :bob",
			"SELECT 42",
		},
		{
			[]Param{{String, "hi", "1"}},
			"SELECT :1",
			"SELECT $x$hi$x$",
		},
		{
			[]Param{{String, "$hi", "x3"}},
			"SELECT :x3",
			"SELECT $x$$hi$x$",
		},
		{
			[]Param{{String, "$$hi", "woo_woo"}},
			"SELECT :woo_woo",
			"SELECT $x$$$hi$x$",
		},
		{
			[]Param{{JSON, `"hi"`, "what/no"}},
			"SELECT :what/no",
			`SELECT $x$"hi"$x$::JSON`,
		},
		{
			[]Param{{JSON, `["hi"]`, "easy"}},
			"SELECT :easy",
			`SELECT $x$["hi"]$x$::JSON`,
		},
	}

	for _, tt := range tests {
		for _, p := range tt.params {
			ok, err := Validate(p)
			assert.True(t, ok)
			assert.NoError(t, err)
		}
		new, err := Subst(tt.sql, tt.params...)
		if err != nil {
			t.Error(err)
			return
		}
		t.Log(tt.expected, new)
		assert.Equal(t, tt.expected, new)
	}
}
