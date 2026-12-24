package mcpTool

import (
	"fmt"
	"strconv"
	"strings"
)

func scalarToString(v any) string {
	switch value := v.(type) {
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(value)
	case string:
		return value
	default:
		return fmt.Sprintf("%v", value)
	}
}

func manifestTypeToJSONType(t string) string {
	lower := strings.ToLower(strings.TrimSpace(t))
	if strings.HasPrefix(lower, "[]") || lower == "array" {
		return "array"
	}
	switch lower {
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "integer":
		return "integer"
	case "bool", "boolean":
		return "boolean"
	case "float", "float32", "float64", "number":
		return "number"
	case "json", "object", "map":
		return "object"
	default:
		return "string"
	}
}

func arrayItemJSONType(t string) string {
	trimmed := strings.TrimSpace(t)
	if strings.HasPrefix(trimmed, "[]") {
		if item := manifestTypeToJSONType(strings.TrimPrefix(trimmed, "[]")); item != "array" {
			return item
		}
	}
	return "string"
}
