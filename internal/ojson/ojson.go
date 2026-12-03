// Copied from SessionLab (C:\ProUARLabKit\backend\internal\ojson), 2026-12-03, unchanged apart from this line.
// Package ojson reads and writes JSON with the key order kept, and writes it byte for byte as Python's
// json.dump(obj, ensure_ascii=False, indent=2) does (with "\r\n" line ends). The configuration generator was written
// in Python first (generator/make-test-configs.py); its Go port (internal/generator) must give the same files, and a
// ProfileUnity export keeps its fields in the Console's order, so order matters for a readable diff too.
package ojson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// KV is one member of an Object.
type KV struct {
	Key string
	Val any
}

// Object is a JSON object with its member order. Values are string, json.Number, bool, nil, []any or *Object.
type Object struct{ kv []KV }

// NewObject builds an object from key/value pairs in order.
func NewObject(pairs ...KV) *Object {
	o := &Object{}
	for _, p := range pairs {
		o.Set(p.Key, p.Val)
	}
	return o
}

// Members returns the members in order (do not modify).
func (o *Object) Members() []KV { return o.kv }

// Get returns a member's value.
func (o *Object) Get(k string) (any, bool) {
	for _, p := range o.kv {
		if p.Key == k {
			return p.Val, true
		}
	}
	return nil, false
}

// Has says whether a member exists.
func (o *Object) Has(k string) bool { _, ok := o.Get(k); return ok }

// Set replaces a member's value in place, or appends a new member (Python dict semantics).
func (o *Object) Set(k string, v any) {
	for i, p := range o.kv {
		if p.Key == k {
			o.kv[i].Val = v
			return
		}
	}
	o.kv = append(o.kv, KV{k, v})
}

// SetDefault returns the member's value, adding it with v first when it is missing (Python setdefault).
func (o *Object) SetDefault(k string, v any) any {
	if cur, ok := o.Get(k); ok {
		return cur
	}
	o.kv = append(o.kv, KV{k, v})
	return v
}

// Delete removes a member (no error when it is missing).
func (o *Object) Delete(k string) {
	for i, p := range o.kv {
		if p.Key == k {
			o.kv = append(o.kv[:i], o.kv[i+1:]...)
			return
		}
	}
}

// String returns a string member ("" when missing or not a string).
func (o *Object) String(k string) string {
	v, _ := o.Get(k)
	s, _ := v.(string)
	return s
}

// List returns an array member (nil when missing or not an array).
func (o *Object) List(k string) []any {
	v, _ := o.Get(k)
	l, _ := v.([]any)
	return l
}

// Obj returns an object member (nil when missing or not an object).
func (o *Object) Obj(k string) *Object {
	v, _ := o.Get(k)
	ob, _ := v.(*Object)
	return ob
}

// Clone returns a deep copy of any value.
func Clone(v any) any {
	switch t := v.(type) {
	case *Object:
		if t == nil {
			return (*Object)(nil)
		}
		c := &Object{kv: make([]KV, len(t.kv))}
		for i, p := range t.kv {
			c.kv[i] = KV{p.Key, Clone(p.Val)}
		}
		return c
	case []any:
		c := make([]any, len(t))
		for i, e := range t {
			c[i] = Clone(e)
		}
		return c
	default:
		return v
	}
}

// CloneObject is Clone for an object.
func CloneObject(o *Object) *Object { return Clone(o).(*Object) }

// Parse reads one JSON value (a leading UTF-8 BOM is skipped).
func Parse(data []byte) (any, error) {
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	v, err := parseValue(d)
	if err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("ojson: data after the JSON value")
	}
	return v, nil
}

// ParseObject reads a JSON object.
func ParseObject(data []byte) (*Object, error) {
	v, err := Parse(data)
	if err != nil {
		return nil, err
	}
	o, ok := v.(*Object)
	if !ok {
		return nil, errors.New("ojson: not a JSON object")
	}
	return o, nil
}

func parseValue(d *json.Decoder) (any, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch x := t.(type) {
	case json.Delim:
		switch x {
		case '{':
			o := &Object{}
			for d.More() {
				kt, err := d.Token()
				if err != nil {
					return nil, err
				}
				k, _ := kt.(string)
				v, err := parseValue(d)
				if err != nil {
					return nil, err
				}
				o.Set(k, v) // a duplicate key keeps its first position, last value wins (as Python)
			}
			_, err := d.Token()
			return o, err
		case '[':
			l := []any{}
			for d.More() {
				v, err := parseValue(d)
				if err != nil {
					return nil, err
				}
				l = append(l, v)
			}
			_, err := d.Token()
			return l, err
		}
		return nil, fmt.Errorf("ojson: unexpected %v", x)
	default:
		return x, nil // string, json.Number, bool, nil
	}
}

// MarshalPython writes v as Python's json.dumps(v, ensure_ascii=False, indent=2), with "\r\n" line ends as the
// generator wrote its files (open(..., newline='\r\n')). No trailing line end.
func MarshalPython(v any) ([]byte, error) {
	var b bytes.Buffer
	if err := writeValue(&b, v, 0); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

const nl = "\r\n"

func writeValue(b *bytes.Buffer, v any, depth int) error {
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if t {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		writeString(b, t)
	case json.Number:
		b.WriteString(pyNumber(string(t)))
	case int:
		b.WriteString(strconv.Itoa(t))
	case float64:
		b.WriteString(pyFloat(t))
	case *Object:
		if t == nil {
			b.WriteString("null")
			return nil
		}
		if len(t.kv) == 0 {
			b.WriteString("{}")
			return nil
		}
		b.WriteString("{" + nl)
		for i, p := range t.kv {
			b.WriteString(strings.Repeat("  ", depth+1))
			writeString(b, p.Key)
			b.WriteString(": ")
			if err := writeValue(b, p.Val, depth+1); err != nil {
				return err
			}
			if i < len(t.kv)-1 {
				b.WriteString(",")
			}
			b.WriteString(nl)
		}
		b.WriteString(strings.Repeat("  ", depth) + "}")
	case []any:
		if len(t) == 0 {
			b.WriteString("[]")
			return nil
		}
		b.WriteString("[" + nl)
		for i, e := range t {
			b.WriteString(strings.Repeat("  ", depth+1))
			if err := writeValue(b, e, depth+1); err != nil {
				return err
			}
			if i < len(t)-1 {
				b.WriteString(",")
			}
			b.WriteString(nl)
		}
		b.WriteString(strings.Repeat("  ", depth) + "]")
	default:
		return fmt.Errorf("ojson: cannot write %T", v)
	}
	return nil
}

// writeString escapes as Python with ensure_ascii=False: \" \\ \n \r \t \b \f, other control characters as \u00xx,
// everything else (non-ASCII included) as is.
func writeString(b *bytes.Buffer, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 {
				fmt.Fprintf(b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}

// pyNumber writes a number as Python re-serialises what json.load read: integers as they are, floats in repr form.
func pyNumber(lit string) string {
	if !strings.ContainsAny(lit, ".eE") {
		return lit
	}
	f, err := strconv.ParseFloat(lit, 64)
	if err != nil {
		return lit
	}
	return pyFloat(f)
}

// pyFloat is Python's float repr: shortest round-trip digits, fixed notation for 1e-4 <= |f| < 1e16 (always with a
// fraction part), else exponent notation with at least two exponent digits.
func pyFloat(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case math.IsNaN(f):
		return "NaN"
	}
	a := math.Abs(f)
	if f == 0 || (a >= 1e-4 && a < 1e16) {
		s := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return s
	}
	s := strconv.FormatFloat(f, 'e', -1, 64) // e.g. 1e-05, 1.5e+16
	return s
}
