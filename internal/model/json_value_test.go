package model

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestParseJSONValue(t *testing.T) {
	value, err := ParseJSONValue([]byte(`{"name":"erk","active":true,"count":3}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	if value.Kind() != JSONKindObject {
		t.Fatalf("expected object, got %v", value.Kind())
	}

	name, ok := value.Lookup("name")
	if !ok {
		t.Fatal("name not found")
	}

	if got, ok := name.StringValue(); !ok || got != "erk" {
		t.Fatalf("unexpected name: %q, %v", got, ok)
	}
}

func TestRejectDuplicateKeys(t *testing.T) {
	inputs := []string{
		`{"a":1,"a":2}`,
		`{"outer":{"a":1,"a":2}}`,
	}

	for _, input := range inputs {
		if _, err := ParseJSONValue([]byte(input), 1024); err == nil {
			t.Fatalf("expected duplicate key rejection: %s", input)
		}
	}
}

func TestRejectTrailingJSON(t *testing.T) {
	_, err := ParseJSONValue([]byte(`{"a":1} {"b":2}`), 1024)
	if err == nil {
		t.Fatal("expected trailing JSON rejection")
	}
}

func TestRejectInvalidUTF8(t *testing.T) {
	input := []byte{'"', 0xff, '"'}
	if _, err := ParseJSONValue(input, 1024); err == nil {
		t.Fatal("expected invalid UTF-8 rejection")
	}
}

func TestNumberNormalization(t *testing.T) {
	equivalent := []string{
		"1",
		"1.0",
		"1.00",
		"10e-1",
		"100e-2",
	}

	var expected []byte

	for i, input := range equivalent {
		value, err := NewJSONNumber(input)
		if err != nil {
			t.Fatalf("%s: %v", input, err)
		}

		got := value.CanonicalBytes()
		if i == 0 {
			expected = got
			continue
		}

		if !bytes.Equal(expected, got) {
			t.Fatalf("%s normalized to %s, expected %s", input, got, expected)
		}
	}
}

func TestNumberExponentBoundaryWithFraction(t *testing.T) {
	value, err := NewJSONNumber("1.20e-1000")
	if err != nil {
		t.Fatalf("expected valid number at exponent boundary: %v", err)
	}

	got := value.CanonicalBytes()
	if string(got) != "12e-1001" {
		t.Fatalf("unexpected canonical representation: %s", got)
	}
}

func TestNegativeZero(t *testing.T) {
	value, err := NewJSONNumber("-0.000e10")
	if err != nil {
		t.Fatal(err)
	}

	if got := string(value.CanonicalBytes()); got != "0" {
		t.Fatalf("expected 0, got %s", got)
	}
}

func TestCanonicalObjectOrdering(t *testing.T) {
	value, err := ParseJSONValue([]byte(`{"z":1,"a":2,"m":3}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	expected := `{"a":2,"m":3,"z":1}`
	if got := string(value.CanonicalBytes()); got != expected {
		t.Fatalf("got %s, expected %s", got, expected)
	}
}

func TestExplicitNullAndAbsent(t *testing.T) {
	value, err := ParseJSONValue([]byte(`{"present":null}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	present, ok := value.Lookup("present")
	if !ok || !present.IsNull() {
		t.Fatal("expected explicit null")
	}

	if _, ok := value.Lookup("absent"); ok {
		t.Fatal("absent key must not be found")
	}
}

func TestConstructorDefensiveCopy(t *testing.T) {
	input := []JSONValue{NewJSONString("original")}

	value, err := NewJSONArray(input)
	if err != nil {
		t.Fatal(err)
	}

	input[0] = NewJSONString("changed")

	elements := value.Elements()
	got, _ := elements[0].StringValue()

	if got != "original" {
		t.Fatalf("expected original, got %s", got)
	}

	elements[0] = NewJSONString("mutated")

	again := value.Elements()
	got, _ = again[0].StringValue()

	if got != "original" {
		t.Fatalf("internal value mutated: %s", got)
	}
}

func TestObjectRejectsDuplicateMembers(t *testing.T) {
	first, _ := NewJSONMember("key", NewJSONNumberMust("1"))
	second, _ := NewJSONMember("key", NewJSONNumberMust("2"))

	_, err := NewJSONObject([]JSONMember{first, second})
	if err == nil {
		t.Fatal("expected duplicate member rejection")
	}
}

func NewJSONNumberMust(token string) JSONValue {
	value, err := NewJSONNumber(token)
	if err != nil {
		panic(err)
	}
	return value
}

func TestMaximumInputSize(t *testing.T) {
	_, err := ParseJSONValue([]byte(`{"a":1}`), 2)
	if err == nil {
		t.Fatal("expected maximum size rejection")
	}
}

func TestInvalidZeroValue(t *testing.T) {
	var value JSONValue

	if value.IsValid() {
		t.Fatal("zero value must be invalid")
	}

	if value.CanonicalBytes() != nil {
		t.Fatal("invalid value must not be serialized")
	}
}

func TestJSONValueMarshalJSON(t *testing.T) {
	value, err := ParseJSONValue([]byte(`{"count":2,"nested":{"enabled":true},"items":[1,"two",null]}`), 1024)
	if err != nil {
		t.Fatal(err)
	}

	got, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}

	const want = `{"count":2,"items":[1,"two",null],"nested":{"enabled":true}}`
	if string(got) != want {
		t.Fatalf("MarshalJSON() = %s, want %s", got, want)
	}
}
