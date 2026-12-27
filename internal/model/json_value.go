package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

type JSONKind uint8

const (
	JSONKindInvalid JSONKind = iota
	JSONKindNull
	JSONKindBoolean
	JSONKindString
	JSONKindNumber
	JSONKindArray
	JSONKindObject
)

type JSONValue struct {
	kind    JSONKind
	boolean bool
	text    string
	array   []JSONValue
	object  []JSONMember
}

type JSONMember struct {
	key   string
	value JSONValue
}

func NewJSONNull() JSONValue {
	return JSONValue{kind: JSONKindNull}
}

func NewJSONBoolean(value bool) JSONValue {
	return JSONValue{kind: JSONKindBoolean, boolean: value}
}

func NewJSONString(value string) JSONValue {
	return JSONValue{kind: JSONKindString, text: value}
}

func NewJSONNumber(token string) (JSONValue, error) {
	normalized, err := normalizeNumber(token)
	if err != nil {
		return JSONValue{}, err
	}
	return JSONValue{kind: JSONKindNumber, text: normalized}, nil
}

func NewJSONArray(values []JSONValue) (JSONValue, error) {
	result := make([]JSONValue, len(values))
	for i, value := range values {
		if !value.IsValid() {
			return JSONValue{}, fmt.Errorf("array element %d is invalid", i)
		}
		result[i] = cloneJSONValue(value)
	}
	return JSONValue{kind: JSONKindArray, array: result}, nil
}

func NewJSONMember(key string, value JSONValue) (JSONMember, error) {
	if key == "" {
		return JSONMember{}, errors.New("JSON object key must not be empty")
	}
	if !utf8.ValidString(key) {
		return JSONMember{}, errors.New("JSON object key is not valid UTF-8")
	}
	if !value.IsValid() {
		return JSONMember{}, errors.New("JSON member value is invalid")
	}
	return JSONMember{key: key, value: cloneJSONValue(value)}, nil
}

func NewJSONObject(members []JSONMember) (JSONValue, error) {
	result := make([]JSONMember, len(members))
	seen := make(map[string]struct{}, len(members))

	for i, member := range members {
		if member.key == "" {
			return JSONValue{}, fmt.Errorf("member %d has an empty key", i)
		}
		if !utf8.ValidString(member.key) {
			return JSONValue{}, fmt.Errorf("member %d has an invalid UTF-8 key", i)
		}
		if !member.value.IsValid() {
			return JSONValue{}, fmt.Errorf("member %q has an invalid value", member.key)
		}
		if _, exists := seen[member.key]; exists {
			return JSONValue{}, fmt.Errorf("duplicate JSON object key %q", member.key)
		}
		seen[member.key] = struct{}{}
		result[i] = JSONMember{
			key:   member.key,
			value: cloneJSONValue(member.value),
		}
	}

	return JSONValue{kind: JSONKindObject, object: result}, nil
}

func (m JSONMember) Key() string {
	return m.key
}

func (m JSONMember) Value() JSONValue {
	return cloneJSONValue(m.value)
}

func (v JSONValue) Kind() JSONKind {
	return v.kind
}

func (v JSONValue) IsValid() bool {
	switch v.kind {
	case JSONKindNull, JSONKindBoolean:
		return true
	case JSONKindString:
		return utf8.ValidString(v.text)
	case JSONKindNumber:
		return validCanonicalNumber(v.text)
	case JSONKindArray:
		for _, item := range v.array {
			if !item.IsValid() {
				return false
			}
		}
		return true
	case JSONKindObject:
		seen := make(map[string]struct{}, len(v.object))
		for _, member := range v.object {
			if member.key == "" || !utf8.ValidString(member.key) || !member.value.IsValid() {
				return false
			}
			if _, exists := seen[member.key]; exists {
				return false
			}
			seen[member.key] = struct{}{}
		}
		return true
	default:
		return false
	}
}

func (v JSONValue) IsNull() bool {
	return v.kind == JSONKindNull
}

func (v JSONValue) Boolean() (bool, bool) {
	if v.kind != JSONKindBoolean {
		return false, false
	}
	return v.boolean, true
}

func (v JSONValue) StringValue() (string, bool) {
	if v.kind != JSONKindString {
		return "", false
	}
	return v.text, true
}

func (v JSONValue) NumberString() (string, bool) {
	if v.kind != JSONKindNumber {
		return "", false
	}
	return v.text, true
}

func (v JSONValue) Lookup(key string) (JSONValue, bool) {
	if v.kind != JSONKindObject {
		return JSONValue{}, false
	}
	for _, member := range v.object {
		if member.key == key {
			return cloneJSONValue(member.value), true
		}
	}
	return JSONValue{}, false
}

func (v JSONValue) Elements() []JSONValue {
	if v.kind != JSONKindArray {
		return nil
	}
	result := make([]JSONValue, len(v.array))
	for i, item := range v.array {
		result[i] = cloneJSONValue(item)
	}
	return result
}

func (v JSONValue) Members() []JSONMember {
	if v.kind != JSONKindObject {
		return nil
	}
	result := make([]JSONMember, len(v.object))
	for i, member := range v.object {
		result[i] = JSONMember{
			key:   member.key,
			value: cloneJSONValue(member.value),
		}
	}
	return result
}

func cloneJSONValue(v JSONValue) JSONValue {
	result := v

	if v.array != nil {
		result.array = make([]JSONValue, len(v.array))
		for i, item := range v.array {
			result.array[i] = cloneJSONValue(item)
		}
	}

	if v.object != nil {
		result.object = make([]JSONMember, len(v.object))
		for i, member := range v.object {
			result.object[i] = JSONMember{
				key:   member.key,
				value: cloneJSONValue(member.value),
			}
		}
	}

	return result
}

func ParseJSONValue(data []byte, maxBytes uint64) (JSONValue, error) {
	if maxBytes == 0 {
		return JSONValue{}, errors.New("maximum JSON size must be greater than zero")
	}
	if uint64(len(data)) > maxBytes {
		return JSONValue{}, errors.New("JSON input exceeds maximum size")
	}
	if !utf8.Valid(data) {
		return JSONValue{}, errors.New("JSON input is not valid UTF-8")
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	value, err := decodeJSONValue(decoder)
	if err != nil {
		return JSONValue{}, err
	}

	var trailing json.Token
	err = decoder.Decode(&trailing)
	if err != io.EOF {
		if err == nil {
			return JSONValue{}, errors.New("JSON input contains trailing value")
		}
		return JSONValue{}, fmt.Errorf("invalid trailing JSON data: %w", err)
	}

	return value, nil
}

func decodeJSONValue(decoder *json.Decoder) (JSONValue, error) {
	token, err := decoder.Token()
	if err != nil {
		return JSONValue{}, err
	}

	switch value := token.(type) {
	case nil:
		return NewJSONNull(), nil

	case bool:
		return NewJSONBoolean(value), nil

	case string:
		if !utf8.ValidString(value) {
			return JSONValue{}, errors.New("JSON string is not valid UTF-8")
		}
		return NewJSONString(value), nil

	case json.Number:
		return NewJSONNumber(string(value))

	case json.Delim:
		switch value {
		case '[':
			var elements []JSONValue
			for decoder.More() {
				element, err := decodeJSONValue(decoder)
				if err != nil {
					return JSONValue{}, err
				}
				elements = append(elements, element)
			}
			if _, err := decoder.Token(); err != nil {
				return JSONValue{}, err
			}
			return NewJSONArray(elements)

		case '{':
			var members []JSONMember
			seen := make(map[string]struct{})

			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return JSONValue{}, err
				}

				key, ok := keyToken.(string)
				if !ok {
					return JSONValue{}, errors.New("JSON object key is not a string")
				}
				if _, exists := seen[key]; exists {
					return JSONValue{}, fmt.Errorf("duplicate JSON object key %q", key)
				}
				seen[key] = struct{}{}

				memberValue, err := decodeJSONValue(decoder)
				if err != nil {
					return JSONValue{}, err
				}

				member, err := NewJSONMember(key, memberValue)
				if err != nil {
					return JSONValue{}, err
				}
				members = append(members, member)
			}

			if _, err := decoder.Token(); err != nil {
				return JSONValue{}, err
			}
			return NewJSONObject(members)

		default:
			return JSONValue{}, fmt.Errorf("unexpected JSON delimiter %q", value)
		}

	default:
		return JSONValue{}, fmt.Errorf("unsupported JSON token %T", token)
	}
}

func (v JSONValue) MarshalJSON() ([]byte, error) {
	if !v.IsValid() {
		return nil, errors.New("cannot marshal invalid JSON value")
	}
	return v.CanonicalBytes(), nil
}

func (v JSONValue) CanonicalBytes() []byte {
	if !v.IsValid() {
		return nil
	}

	var buffer bytes.Buffer
	if err := appendCanonical(&buffer, v); err != nil {
		return nil
	}
	return buffer.Bytes()
}

func appendCanonical(buffer *bytes.Buffer, value JSONValue) error {
	switch value.kind {
	case JSONKindNull:
		buffer.WriteString("null")

	case JSONKindBoolean:
		if value.boolean {
			buffer.WriteString("true")
		} else {
			buffer.WriteString("false")
		}

	case JSONKindString:
		encoded, err := json.Marshal(value.text)
		if err != nil {
			return err
		}
		buffer.Write(encoded)

	case JSONKindNumber:
		buffer.WriteString(value.text)

	case JSONKindArray:
		buffer.WriteByte('[')
		for i, item := range value.array {
			if i > 0 {
				buffer.WriteByte(',')
			}
			if err := appendCanonical(buffer, item); err != nil {
				return err
			}
		}
		buffer.WriteByte(']')

	case JSONKindObject:
		members := make([]JSONMember, len(value.object))
		copy(members, value.object)
		sort.Slice(members, func(i, j int) bool {
			return members[i].key < members[j].key
		})

		buffer.WriteByte('{')
		for i, member := range members {
			if i > 0 {
				buffer.WriteByte(',')
			}
			key, err := json.Marshal(member.key)
			if err != nil {
				return err
			}
			buffer.Write(key)
			buffer.WriteByte(':')
			if err := appendCanonical(buffer, member.value); err != nil {
				return err
			}
		}
		buffer.WriteByte('}')

	default:
		return errors.New("invalid JSON value")
	}

	return nil
}

func validCanonicalNumber(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}

	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()

	var number json.Number
	if err := decoder.Decode(&number); err != nil {
		return false
	}

	var trailing any
	return decoder.Decode(&trailing) == io.EOF &&
		string(number) == value
}

func normalizeNumber(token string) (string, error) {
	if len(token) == 0 || len(token) > 128 {
		return "", errors.New("JSON number token length must be between 1 and 128 bytes")
	}

	decoder := json.NewDecoder(strings.NewReader(token))
	decoder.UseNumber()

	var parsed json.Number
	if err := decoder.Decode(&parsed); err != nil {
		return "", fmt.Errorf("invalid JSON number: %w", err)
	}

	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return "", errors.New("JSON number contains trailing data")
	}

	s := string(parsed)
	negative := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")

	exponent := int64(0)
	if index := strings.IndexAny(s, "eE"); index >= 0 {
		exp, err := strconv.ParseInt(s[index+1:], 10, 64)
		if err != nil || exp < -1000 || exp > 1000 {
			return "", errors.New("JSON number exponent exceeds permitted range")
		}
		exponent = exp
		s = s[:index]
	}

	fractionDigits := int64(0)
	if index := strings.IndexByte(s, '.'); index >= 0 {
		fractionDigits = int64(len(s) - index - 1)
		s = s[:index] + s[index+1:]
	}

	digits := strings.TrimLeft(s, "0")
	if digits == "" {
		return "0", nil
	}
	if len(digits) > 100 {
		return "", errors.New("JSON number exceeds 100 significant digits")
	}

	scale := exponent - fractionDigits
	for strings.HasSuffix(digits, "0") {
		digits = strings.TrimSuffix(digits, "0")
		scale++
	}

	var result string
	if scale >= 0 {
		result = digits + strings.Repeat("0", int(scale))
	} else {
		point := int64(len(digits)) + scale
		if point > 0 {
			result = digits[:point] + "." + digits[point:]
		} else {
			result = "0." + strings.Repeat("0", int(-point)) + digits
		}
	}

	if len(result) > 128 {
		result = digits + "e" + strconv.FormatInt(scale, 10)
	}

	if negative {
		result = "-" + result
	}
	return result, nil
}
