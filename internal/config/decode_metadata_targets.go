package config

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func decodeMetadata(value any) (SuiteMetadata, error) {
	object, err := requireObject(value, "metadata")
	if err != nil {
		return SuiteMetadata{}, err
	}
	if err := rejectUnknownFields(object, "metadata", "id", "name", "description"); err != nil {
		return SuiteMetadata{}, err
	}
	if err := requireFields(object, "metadata", "id", "name"); err != nil {
		return SuiteMetadata{}, err
	}

	id, err := requireString(object["id"], "metadata.id")
	if err != nil {
		return SuiteMetadata{}, err
	}
	name, err := requireString(object["name"], "metadata.name")
	if err != nil {
		return SuiteMetadata{}, err
	}
	if id == "" || strings.TrimSpace(id) != id || len(id) > 128 {
		return SuiteMetadata{}, invalid("metadata.id", errors.New("must be non-empty, trimmed, and at most 128 bytes"))
	}
	if name == "" || strings.TrimSpace(name) != name || len(name) > 256 {
		return SuiteMetadata{}, invalid("metadata.name", errors.New("must be non-empty, trimmed, and at most 256 bytes"))
	}

	result := SuiteMetadata{
		ID:   model.SuiteID(id),
		Name: name,
	}

	if raw, exists := object["description"]; exists {
		description, err := requireString(raw, "metadata.description")
		if err != nil {
			return SuiteMetadata{}, err
		}
		if len(description) > 4096 {
			return SuiteMetadata{}, invalid("metadata.description", errors.New("must be at most 4096 bytes"))
		}
		result.Description = description
	}

	return result, nil
}

func decodeTargets(value any) ([]SuiteTarget, error) {
	array, err := requireArray(value, "targets")
	if err != nil {
		return nil, err
	}
	if len(array) == 0 {
		return nil, invalid("targets", errors.New("at least one target is required"))
	}

	result := make([]SuiteTarget, 0, len(array))
	seen := make(map[model.TargetID]struct{}, len(array))

	for i, raw := range array {
		path := indexedPath("targets", i)
		object, err := requireObject(raw, path)
		if err != nil {
			return nil, err
		}
		if err := rejectUnknownFields(object, path, "id", "url", "method", "headers"); err != nil {
			return nil, err
		}
		if err := requireFields(object, path, "id", "url", "method"); err != nil {
			return nil, err
		}

		idText, err := requireString(object["id"], path+".id")
		if err != nil {
			return nil, err
		}
		url, err := requireString(object["url"], path+".url")
		if err != nil {
			return nil, err
		}
		method, err := requireString(object["method"], path+".method")
		if err != nil {
			return nil, err
		}

		id := model.TargetID(idText)
		if strings.TrimSpace(idText) == "" {
			return nil, invalid(path+".id", errors.New("must not be empty"))
		}
		if _, exists := seen[id]; exists {
			return nil, invalid(path+".id", errors.New("duplicate target ID"))
		}
		seen[id] = struct{}{}

		if strings.TrimSpace(url) == "" {
			return nil, invalid(path+".url", errors.New("must not be empty"))
		}
		if err := validateSuiteURL(url, path+".url"); err != nil {
			return nil, err
		}

		if method == "" {
			return nil, invalid(path+".method", errors.New("must not be empty"))
		}
		for _, r := range method {
			if r < 'A' || r > 'Z' {
				return nil, invalid(path+".method", errors.New("must contain uppercase ASCII letters only"))
			}
		}

		headers := make(http.Header)
		if rawHeaders, exists := object["headers"]; exists {
			headers, err = decodeHeaders(rawHeaders, path+".headers")
			if err != nil {
				return nil, err
			}
		}

		if err := validateSuiteHeaders(headers, path+".headers", false); err != nil {
			return nil, err
		}

		result = append(result, SuiteTarget{
			ID:      id,
			URL:     url,
			Method:  method,
			Headers: headersToMap(headers),
		})
	}

	return result, nil
}

func decodeHeaders(value any, path string) (http.Header, error) {
	object, err := requireObject(value, path)
	if err != nil {
		return nil, err
	}

	headers := make(http.Header, len(object))
	for name, rawValues := range object {
		values, err := requireArray(rawValues, path+"."+name)
		if err != nil {
			return nil, err
		}

		decoded := make([]string, 0, len(values))
		for i, raw := range values {
			text, err := requireString(raw, indexedPath(path+"."+name, i))
			if err != nil {
				return nil, err
			}
			decoded = append(decoded, text)
		}
		headers[name] = decoded
	}
	return headers, nil
}

func headersToMap(headers http.Header) map[string][]string {
	result := make(map[string][]string, len(headers))
	for name, values := range headers {
		result[name] = append([]string(nil), values...)
	}
	return result
}

func indexedPath(path string, index int) string {
	return path + "[" + strconv.Itoa(index) + "]"
}
