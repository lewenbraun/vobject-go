package jcal

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/lewenbraun/vobject/internal/vobject"
)

var errUnexpectedToken = errors.New("jcal: unexpected token")

func ParseTree(input io.Reader) (any, error) {
	decoder := json.NewDecoder(input)
	decoder.UseNumber()
	tree, err := readValue(decoder)
	if err != nil {
		return nil, err
	}

	return tree, nil
}

func readValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}

	switch typed := token.(type) {
	case json.Delim:
		return readContainer(decoder, typed)
	case json.Number:
		if integer, err := strconv.ParseInt(string(typed), 10, 64); err == nil {
			return vobject.JSONNumber(strconv.FormatInt(integer, 10)), nil
		}

		return vobject.JSONNumber(typed), nil
	default:
		return typed, nil
	}
}

func readContainer(decoder *json.Decoder, opening json.Delim) (any, error) {
	switch opening {
	case '[':
		return readList(decoder)
	case '{':
		return readObject(decoder)
	}

	return nil, errUnexpectedToken
}

func readList(decoder *json.Decoder) ([]any, error) {
	items := []any{}
	for decoder.More() {
		item, err := readValue(decoder)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	_, err := decoder.Token()

	return items, err
}

func readObject(decoder *json.Decoder) (*vobject.JSONObject, error) {
	object := vobject.NewJSONObject()
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, err
		}

		key, _ := keyToken.(string)
		item, err := readValue(decoder)
		if err != nil {
			return nil, err
		}

		object.Set(key, item)
	}

	_, err := decoder.Token()

	return object, err
}

func ParseTreeText(text string) (any, error) {
	return ParseTree(strings.NewReader(text))
}
