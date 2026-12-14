package service

import (
	"reflect"
	"strconv"
)

// Only descend through known protocol keys. User-defined keys (e.g. schema
// properties) and values must never appear in logs. Called only on mismatch.
func integrityDifference(path string, before, after any, depth int) (string, string) {
	if depth >= 12 {
		return path, "changed"
	}
	switch src := before.(type) {
	case []any:
		if dst, ok := after.([]any); ok {
			for i := range min(len(src), len(dst)) {
				if !reflect.DeepEqual(src[i], dst[i]) {
					return integrityDifference(path+"["+strconv.Itoa(i)+"]", src[i], dst[i], depth+1)
				}
			}
			if len(src) > len(dst) {
				return path + "[" + strconv.Itoa(len(dst)) + "]", "removed"
			}
			return path + "[" + strconv.Itoa(len(src)) + "]", "added"
		}
	case map[string]any:
		if dst, ok := after.(map[string]any); ok {
			for _, key := range []string{"type", "role", "id", "call_id", "tool_call_id", "name", "content", "text", "output", "arguments", "input", "summary", "encrypted_content", "image_url", "file_id", "file_data", "tools", "parameters", "function", "effort", "mode", "format"} {
				a, hasA := src[key]
				b, hasB := dst[key]
				if hasA && !hasB {
					return path + "." + key, "removed"
				}
				if !hasA && hasB {
					return path + "." + key, "added"
				}
				if hasA && !reflect.DeepEqual(a, b) {
					return integrityDifference(path+"."+key, a, b, depth+1)
				}
			}
			return path + ".*", "unknown_field"
		}
	}
	if reflect.TypeOf(before) != reflect.TypeOf(after) {
		return path, "type_changed"
	}
	return path, "changed"
}
