package evaluator

import (
	"errors"
	"math/big"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func equalJSON(left, right model.JSONValue) (bool, error) {
	if !left.IsValid() || !right.IsValid() {
		return false, errors.New("cannot compare invalid JSON values")
	}
	if left.Kind() != right.Kind() {
		return false, nil
	}

	switch left.Kind() {
	case model.JSONKindNull:
		return true, nil

	case model.JSONKindBoolean:
		l, _ := left.Boolean()
		r, _ := right.Boolean()
		return l == r, nil

	case model.JSONKindString:
		l, _ := left.StringValue()
		r, _ := right.StringValue()
		return l == r, nil

	case model.JSONKindNumber:
		comparison, err := compareNumbers(left, right)
		return comparison == 0, err

	case model.JSONKindArray:
		l, r := left.Elements(), right.Elements()
		if len(l) != len(r) {
			return false, nil
		}
		for i := range l {
			equal, err := equalJSON(l[i], r[i])
			if err != nil || !equal {
				return equal, err
			}
		}
		return true, nil

	case model.JSONKindObject:
		l, r := left.Members(), right.Members()
		if len(l) != len(r) {
			return false, nil
		}
		for _, member := range l {
			value, exists := right.Lookup(member.Key())
			if !exists {
				return false, nil
			}
			equal, err := equalJSON(member.Value(), value)
			if err != nil || !equal {
				return equal, err
			}
		}
		return true, nil

	default:
		return false, errors.New("unsupported JSON value kind")
	}
}

// compareNumbers returns -1, 0, or 1 using exact decimal arithmetic.
func compareNumbers(left, right model.JSONValue) (int, error) {
	leftText, leftOK := left.NumberString()
	rightText, rightOK := right.NumberString()
	if !leftOK || !rightOK {
		return 0, errors.New("numeric comparison requires JSON numbers")
	}

	leftRat, ok := new(big.Rat).SetString(leftText)
	if !ok {
		return 0, errors.New("invalid canonical left number")
	}
	rightRat, ok := new(big.Rat).SetString(rightText)
	if !ok {
		return 0, errors.New("invalid canonical right number")
	}

	return leftRat.Cmp(rightRat), nil
}
