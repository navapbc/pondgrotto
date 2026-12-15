package grotto

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"regexp"
	"time"

	"github.com/araddon/dateparse"
)

type GrottoType int

const (
	Int32 GrottoType = iota
	Int64
	String
	JSON
	Datetime
	Timestamp
)

type Param struct {
	Type     GrottoType
	Value    any
	Location int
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

func (p *Param) Validate() bool {
	switch p.Type {
	case Int32:
		_, ok := p.Value.(int32)
		if ok {
			return ok
		} else {
			_, ok := p.Value.(int)
			return ok
		}
	case Int64:
		_, ok := p.Value.(int64)
		if ok {
			return ok
		} else {
			_, ok := p.Value.(int)
			return ok
		}
	case String:
		_, ok := p.Value.(string)
		return ok
	case JSON:
		raw := make([]byte, 0)
		v, ok := p.Value.(string)
		if ok {
			raw = []byte(v)
		}
		w, ok := p.Value.([]byte)
		if ok {
			raw = w
		}
		// Now, is it really JSON?
		isValid := json.Valid(raw)
		return isValid
	case Datetime, Timestamp:
		_, ok := p.Value.(time.Time)
		if ok {
			return ok
		}
		v, ok := p.Value.(string)
		_, err := dateparse.ParseAny(v)
		if err != nil {
			return false
		}
		return true
	}

	return false
}

func (p *Param) ToSql() (string, error) {
	switch p.Type {
	case Int32:
		return fmt.Sprintf("%d", p.Value), nil
	case Int64:
		return fmt.Sprintf("%d", p.Value), nil
	case String:
		// We want the quotes; e.g. $$"hi"$$
		return fmt.Sprintf("%s", Tag(p.Value.(string))), nil
	case JSON:
		v, ok := p.Value.(string)
		if ok {
			return Tag(v) + "::JSON", nil
		}
		w, ok := p.Value.([]byte)
		if ok {
			return Tag(string(w)) + "::JSON", nil
		}
		return "nope", fmt.Errorf("no conversion for json %s", p.Value)
	case Datetime, Timestamp:
		return fmt.Sprintf("'%s'", p.Value.(time.Time)), nil
	}
	return "nope", fmt.Errorf("no converstion to sql for %v", p)
}

func Subst(sql string, params []Param) (string, error) {
	// Are all the params valid?
	for _, p := range params {
		if !p.Validate() {
			return "", fmt.Errorf("could not validate %v", p.Value)
		}
	}

	// Now, substitute $1, $2 for each value.
	for _, p := range params {
		re := regexp.MustCompile(fmt.Sprintf("\\$%d", p.Location))
		str, err := p.ToSql()
		if err != nil {
			return "nope", err
		}
		sql = replaceFirst(re, sql, str)
	}
	return sql, nil
}

func replaceFirst(re *regexp.Regexp, text string, repl string) string {
	loc := re.FindStringIndex(text)
	if loc == nil {
		return text
	}
	return text[:loc[0]] + repl + text[loc[1]:]
}
