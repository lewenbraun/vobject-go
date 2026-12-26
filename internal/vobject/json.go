package vobject

import "strconv"

type JSONObject struct {
	Keys   []string
	Values map[string]any
}

func NewJSONObject() *JSONObject {
	return &JSONObject{Keys: []string{}, Values: map[string]any{}}
}

func (o *JSONObject) Set(key string, value any) {
	if _, exists := o.Values[key]; !exists {
		o.Keys = append(o.Keys, key)
	}

	o.Values[key] = value
}

func (o *JSONObject) Get(key string) (any, bool) {
	value, exists := o.Values[key]

	return value, exists
}

func (o *JSONObject) Delete(key string) {
	if _, exists := o.Values[key]; !exists {
		return
	}

	delete(o.Values, key)
	kept := o.Keys[:0]
	for _, candidate := range o.Keys {
		if candidate != key {
			kept = append(kept, candidate)
		}
	}

	o.Keys = kept
}

type JSONNumber string

func (n JSONNumber) Int() int64 {
	whole, err := strconv.ParseInt(string(n), 10, 64)
	if err == nil {
		return whole
	}

	fraction, _ := strconv.ParseFloat(string(n), 64)

	return int64(fraction)
}

func (n JSONNumber) Float() float64 {
	fraction, _ := strconv.ParseFloat(string(n), 64)

	return fraction
}

type JSONValuer interface {
	JSONValue(property *Property) ([]any, error)
}

type JSONAssigner interface {
	AssignJSON(property *Property, values []any)
}

func JSONText(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case JSONNumber:
		return string(typed)
	case bool:
		if typed {
			return "1"
		}

		return ""
	case nil:
		return ""
	}

	return ""
}
