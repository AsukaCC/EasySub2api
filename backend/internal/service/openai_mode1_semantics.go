package service

import (
	"fmt"
	"strings"
)

// This is intentionally a small equivalence map, not a second forwarding
// pipeline. Unknown fields, item types, tools and content remain comparable.
func mode1CanonicalizeCodexRequest(body map[string]any, omitSystem bool) {
	if model, ok := body["model"].(string); ok {
		body["model"] = strings.TrimSpace(model)
	}
	if reasoning, ok := body["reasoning"].(map[string]any); ok {
		if reasoning["effort"] == "minimal" {
			reasoning["effort"] = "none"
		}
		model, _ := body["model"].(string)
		mode, _ := reasoning["mode"].(string)
		effort, _ := reasoning["effort"].(string)
		if !isOpenAIGPT6AstraModel(model) && strings.EqualFold(strings.TrimSpace(mode), "pro") && strings.TrimSpace(effort) == "" {
			reasoning["effort"] = "max"
			delete(reasoning, "mode")
		}
	}
	if text, ok := body["input"].(string); ok {
		body["input"] = []any{}
		if strings.TrimSpace(text) != "" {
			body["input"] = []any{map[string]any{"type": "message", "role": "user", "content": text}}
		}
	}
	// The proven OAuth path promotes text-only system messages into
	// instructions. Retain them as developer for JSON object requests.
	if text, ok := body["text"].(map[string]any); ok {
		if format, ok := text["format"].(map[string]any); ok && format["type"] == "json_object" {
			omitSystem = false
		}
	}
	extractSystemMessagesFromInput(body, omitSystem)
	if instructions, ok := body["instructions"].(string); body["instructions"] == nil || (ok && strings.TrimSpace(instructions) == "") {
		delete(body, "instructions") // an empty instructions field may receive defaults
	}
	_, hasTools := body["tools"]
	if functions, ok := body["functions"].([]any); ok && !hasTools {
		tools := make([]any, 0, len(functions))
		for _, function := range functions {
			tools = append(tools, map[string]any{"type": "function", "function": function})
		}
		body["tools"] = tools
		delete(body, "functions")
	}
	_, hasChoice := body["tool_choice"]
	if choice, exists := body["function_call"]; exists && !hasChoice {
		switch c := choice.(type) {
		case string:
			body["tool_choice"] = c
			delete(body, "function_call")
		case map[string]any:
			if name, ok := c["name"].(string); ok && name != "" {
				body["tool_choice"] = map[string]any{"type": "function", "name": name}
				delete(body, "function_call")
			}
		}
	}
	if tools, ok := body["tools"].([]any); ok {
		for _, raw := range tools {
			tool, ok := raw.(map[string]any)
			if !ok || tool["type"] != "function" {
				continue
			}
			if function, ok := tool["function"].(map[string]any); ok {
				for key, value := range function {
					if _, exists := tool[key]; !exists {
						tool[key] = value
					}
				}
				delete(tool, "function")
			}
		}
	}
	if choice, ok := body["tool_choice"].(map[string]any); ok && choice["type"] == "function" {
		if function, ok := choice["function"].(map[string]any); ok {
			if _, exists := choice["name"]; !exists {
				choice["name"] = function["name"]
			}
			delete(choice, "function")
		}
	}
	// Aliasing reserved tool names is bijective and applied to declarations,
	// choices and call items together. Errors leave invalid input comparable.
	input, ok := body["input"].([]any)
	if !ok {
		return
	}
	for i, raw := range input {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if item["role"] == "tool" && codexToolMessageFieldsKnown(item) {
			callID := firstNonEmptyString(item["call_id"], item["tool_call_id"], item["id"])
			if output, ok := losslessCodexToolOutput(item); ok && callID != "" {
				item = map[string]any{"type": "function_call_output", "call_id": callID, "output": output}
				input[i] = item
			}
		}
		typ, _ := item["type"].(string)
		if typ == "" && (item["role"] == "user" || item["role"] == "assistant" || item["role"] == "developer") {
			typ = "message"
			item["type"] = typ
		}
		switch typ {
		case "message":
			// Message IDs are store=false replay metadata. Content and role
			// stay protected, including multimodal payloads and their order.
			delete(item, "id")
			if text, ok := item["content"].(string); ok {
				item["content"] = []any{map[string]any{"type": "input_text", "text": text}}
			}
			if parts, ok := item["content"].([]any); ok {
				for _, rawPart := range parts {
					if part, ok := rawPart.(map[string]any); ok && (part["type"] == "text" || part["type"] == "output_text") {
						part["type"] = "input_text"
					}
				}
			}
		case "reasoning":
			delete(item, "id")
			delete(item, "call_id")
			if item["summary"] == nil {
				item["summary"] = []any{}
			}
		case "compaction_summary":
			delete(item, "id")
		}
		if isCodexToolCallItemType(typ) {
			id := firstNonEmptyString(item["call_id"], item["id"])
			if id != "" {
				item["call_id"] = id
			}
			delete(item, "id")
		}
	}
}

// Only project the original onto a known wire representation. Never normalize
// arbitrary values on both sides: a rewrite must be consistent across the entire
// call, its output and its references, and cannot merge distinct identifiers.
func reconcileCodexInput(before, after map[string]any) error {
	src, _ := before["input"].([]any)
	dst, _ := after["input"].([]any)
	if len(src) != len(dst) || len(src) == 0 {
		return nil
	}
	declarations := codexAdditionalToolsIDMappings(src)
	forward, reverse := map[string]string{}, map[string]string{}
	for i, raw := range src {
		a, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		b, ok := dst[i].(map[string]any)
		if !ok {
			continue
		}
		typ, _ := a["type"].(string)
		if typ == "message" {
			parts, _ := a["content"].([]any)
			actual, _ := b["content"].([]any)
			for j := range min(len(parts), len(actual)) {
				part, _ := parts[j].(map[string]any)
				other, _ := actual[j].(map[string]any)
				// The message converter JSON-encodes structured text. Only accept the
				// exact serialization, never an arbitrary string or a missing value.
				if part["type"] == "input_text" && part["text"] != nil {
					if _, plain := part["text"].(string); !plain {
						if text, ok := other["text"].(string); ok && text == stringifyCodexContentText(part["text"]) {
							part["text"] = text
						}
					}
				}
			}
		}
		if codexInputItemRequiresName(typ) && firstNonEmptyString(a["name"]) == "" {
			if name := codexInputToolName(a); name != "" && b["name"] == name {
				a["name"] = name
			}
		}
		field := "call_id"
		if typ == "additional_tools" || typ == "item_reference" {
			field = "id"
		} else if !isCodexToolCallItemType(typ) {
			continue
		}
		id, _ := a[field].(string)
		actual, _ := b[field].(string)
		if id == "" || actual == "" {
			continue
		}
		if id != actual {
			if field == "id" && !strings.HasPrefix(id, "call_") {
				if declarations[id] != actual {
					continue
				}
			} else if actual != normalizeCodexCallID(id) &&
				(len(id) <= codexCallIDMaxLength || actual != compactCodexCallID(id)) {
				continue
			}
		}
		if (forward[id] != "" && forward[id] != actual) || (reverse[actual] != "" && reverse[actual] != id) {
			return integrityMismatch(fmt.Sprintf("input[%d].%s", i, field), "inconsistent_reference")
		}
		forward[id], reverse[actual] = actual, id
		a[field] = actual
	}
	return nil
}

func codexToolMessageFieldsKnown(item map[string]any) bool {
	for key := range item {
		switch key {
		case "type", "role", "call_id", "tool_call_id", "id", "content", "output":
		default:
			return false
		}
	}
	if id := firstNonEmptyString(item["call_id"]); id != "" && firstNonEmptyString(item["tool_call_id"]) != "" && firstNonEmptyString(item["tool_call_id"]) != id {
		return false
	}
	return item["type"] == nil || item["type"] == "message"
}
