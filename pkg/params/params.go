package params

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/araddon/dateparse"
)

type GrottoType int

const (
	Int GrottoType = iota
	Int32
	Int64
	String
	JSON
	Datetime
	Timestamp
	NULL
)

type Param struct {
	Type  GrottoType
	Value any
	Name  string
}

// When running unit tests, this function wants to
// be replaced with something that returns a constant.sd
const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

var tagFun func() string = func() string {
	n := 8
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.IntN(len(letters))]
	}
	return string(b)
}

func Tag(before string) string {
	tag := tagFun()
	return "$" + tag + "$" + before + "$" + tag + "$"
}

func Validate(p Param) (bool, error) {
	switch p.Type {
	case Int:
		_, ok := p.Value.(int)
		if ok {
			return ok, nil
		} else {
			return false, fmt.Errorf("could not validate int: %v", p.Value)
		}
	case Int32:
		_, ok := p.Value.(int32)
		if ok {
			return ok, nil
		} else {
			_, ok := p.Value.(int)
			return ok, nil
		}
	case Int64:
		_, ok := p.Value.(int64)
		if ok {
			return ok, nil
		} else {
			_, ok := p.Value.(int)
			return ok, nil
		}
	case String:
		_, ok := p.Value.(string)
		if !ok {
			// Null for strings will become "" in practice
			if p.Value == nil {
				return true, nil
			}
		}
		return ok, nil
	case JSON:
		switch p.Value.(type) {
		case nil:
			return true, nil
		case []byte:
			isValid := json.Valid(p.Value.([]byte))
			if !isValid {
				return false, fmt.Errorf("invalid json bytes: %s", p.Value)
			}
			return isValid, nil
		case string:
			s, ok := p.Value.(string)
			if !ok {
				return false, fmt.Errorf("could not convert value to string: '%v'", p.Value)
			}
			if s == "" {
				// The empty string is not valid JSON
				// https://stackoverflow.com/questions/30621802/why-does-json-parse-fail-with-the-empty-string
				return true, nil
			}
			isValid := json.Valid([]byte(s))
			if !isValid {
				return false, fmt.Errorf("invalid json string: '%s'", p.Value)
			}
			return isValid, nil
		case int, int32, int64, float64:
			return true, nil
		case time.Time:
			return true, nil
		case []string:
			return true, nil
		case map[string]any:
			return true, nil
		case []interface{}:
			return true, nil
		default:
			slog.Error("JSON validation", "name", p.Name, "value", p.Value, "type", fmt.Sprintf("%T", p.Value))
			return false, fmt.Errorf("validate JSON/default")
		}

	case Datetime, Timestamp:
		_, ok := p.Value.(time.Time)
		if ok {
			return ok, nil
		}
		v, ok := p.Value.(string)
		_, err := dateparse.ParseAny(v)
		if err != nil {
			return false, fmt.Errorf("validate could not parse date: %q", p.Value.(string))
		}
		return true, nil
	case NULL:
		return true, nil
	}

	return false, fmt.Errorf("validate fell through")
}

var nullWarning atomic.Bool

func ToSql(p Param) (string, error) {
	switch p.Type {
	case Int:
		return fmt.Sprintf("%d", p.Value), nil
	case Int32:
		return fmt.Sprintf("%d", p.Value), nil
	case Int64:
		return fmt.Sprintf("%d", p.Value), nil
	case String:
		if p.Value == nil {
			return Tag(""), nil
		}
		// We want the quotes; e.g. $$"hi"$$
		return fmt.Sprintf("%s", Tag(p.Value.(string))), nil
	case JSON:
		switch p.Value.(type) {
		case nil:
			return "null", nil
		case string:
			s := p.Value.(string)
			if s == "" {
				// The empty string is not valid JSON.
				// Either we rewrite it to double-quotes, or we interpret it as NULL.
				// Either way is bad. Here, we're going to convert it to NULL.
				if !nullWarning.Load() {
					slog.Warn("interpreting empty string as NULL in JSON->SQL conversion; this warning is only given once")
					nullWarning.Store(true)
				}
				return "NULL", nil
			}
			return Tag(s) + "::JSON", nil
		case []byte:
			return Tag(string(p.Value.([]byte))) + "::JSON", nil
		case int, int32, int64:
			cast, ok := p.Value.(int64)
			if !ok {
				return "nope", fmt.Errorf("could not cast to int64 %d", p.Value)
			}
			return strconv.FormatInt(cast, 10), nil
		case float64:
			cast, ok := p.Value.(float64)
			if !ok {
				return "nope", fmt.Errorf("could not cast to float64 %f", p.Value)
			}
			return strconv.FormatFloat(cast, 'f', -1, 64), nil
		case []string:
			jb, err := json.Marshal(p.Value.([]string))
			if err != nil {
				return "nope", err
			}
			return Tag(string(jb)) + "::JSON", nil
		case map[string]any:
			jb, err := json.Marshal(p.Value.(map[string]any))
			if err != nil {
				return "nope", err
			}
			return Tag(string(jb)) + "::JSON", nil
		case []any:
			jb, err := json.Marshal(p.Value.([]any))
			if err != nil {
				return "nope", err
			}
			return Tag(string(jb)) + "::JSON", nil
		default:
			return "nope", fmt.Errorf("no conversion for json %s (%T)", p.Value, p.Value)
		}
	case Datetime, Timestamp:
		//return fmt.Sprintf("'%s'", p.Value.(time.Time)), nil
		return Tag(fmt.Sprintf("%s", p.Value.(time.Time).Format("2006-01-02 15:04:05.00"))) + "::TIMESTAMP", nil
	case NULL:
		return "NULL", nil
	}
	return "nope", fmt.Errorf("no converstion to sql for %v", p)
}

func Subst(theSql string, params ...Param) (string, error) {
	// Are all the params valid?
	for _, p := range params {
		ok, err := Validate(p)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", fmt.Errorf("could not validate %v %q %T %s", p.Type, p.Value, p.Value, err)
		}
	}
	// Do quoted locations first; these will be : (colon) prefixed.
	for _, p := range params {
		quoted, err := ToSql(p)
		if err != nil {
			return "nope", err
		}
		// sql = replaceFirst(re, sql, str)
		theSql = strings.Replace(theSql, fmt.Sprintf(":%s", p.Name), quoted, -1)
	}
	// Now, do mustaches; these are unquoted.
	for _, p := range params {
		theSql = strings.Replace(theSql,
			fmt.Sprintf("{{%s}}", p.Name),
			fmt.Sprintf("%v", p.Value),
			-1,
		)
	}

	return theSql, nil
}

// func replaceFirst(re *regexp.Regexp, text string, repl string) string {
// 	loc := re.FindStringIndex(text)
// 	if loc == nil {
// 		return text
// 	}
// 	return text[:loc[0]] + repl + text[loc[1]:]

// }
