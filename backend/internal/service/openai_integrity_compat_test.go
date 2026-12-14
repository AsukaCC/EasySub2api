package service

import (
	"encoding/json"
	"strings"
	"testing"

	infraerrors "github.com/AsukaCC/EasySub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestCodexIntegrityForwarding(t *testing.T) {
	a := protectionTestAccount("a")
	a.Extra[requestIntegrityModeKey] = "enforce"
	for _, tc := range []struct {
		name, input string
		opts        codexOAuthTransformOptions
	}{
		{"retained developer", `[{"role":"system","content":"keep"},{"role":"user","content":"hello"}]`, codexOAuthTransformOptions{}},
		{"promoted only", `[{"role":"system","content":"keep"},{"role":"user","content":"hello"}]`, codexOAuthTransformOptions{OmitPromotedSystemMessagesFromInput: true}},
		{"tool declaration and reference", `[{"type":"additional_tools","id":"at_12345678-1234-1234-1234-123456789abc","tools":[]},{"type":"item_reference","id":"at_12345678-1234-1234-1234-123456789abc"}]`, codexOAuthTransformOptions{}},
		{"derived name", `[{"type":"function_call","call_id":"call_a","tool_name":"read","arguments":"{}"}]`, codexOAuthTransformOptions{}},
		{"preserved long id", strings.ReplaceAll(`[{"type":"function_call","call_id":"LONG","name":"read"},{"type":"function_call_output","call_id":"LONG","output":"result"}]`, "LONG", "call_"+strings.Repeat("a", 80)), codexOAuthTransformOptions{PreserveToolCallIDs: true}},
		{"text array", `[{"type":"message","role":"user","content":[{"type":"input_text","text":["a","b"]}]}]`, codexOAuthTransformOptions{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := []byte(`{"model":"gpt-6.3-astra","instructions":"base","input":` + tc.input + `}`)
			var body map[string]any
			require.NoError(t, json.Unmarshal(before, &body))
			applyCodexOAuthTransformWithOptions(body, tc.opts)
			after, err := json.Marshal(body)
			require.NoError(t, err)
			require.NoError(t, checkAccountRequestIntegrity(nil, a, before, after))
		})
	}
}

func TestCodexIntegrityRejectsLossAndRedactsDetails(t *testing.T) {
	a := protectionTestAccount("a")
	for _, tc := range []struct{ name, before, after, field string }{
		{"text", `[{"role":"user","content":"PRIVATE"}]`, `[{"role":"user","content":"tampered"}]`, "input[0].content[0].text"},
		{"unknown", `[{"type":"extension","PRIVATE_KEY":"PRIVATE"}]`, `[{"type":"extension"}]`, "input[0].*"},
		{"reasoning", `[{"type":"reasoning","encrypted_content":"PRIVATE"}]`, `[{"type":"reasoning"}]`, "input[0].encrypted_content"},
		{"dropped image", `[{"role":"user","content":[{"type":"input_image","image_url":"PRIVATE"}]}]`, `[{"role":"user","content":[]}]`, "input[0].content[0]"},
		{"invented name", `[{"type":"function_call","call_id":"call_a"}]`, `[{"type":"function_call","call_id":"fc_a","name":"tool"}]`, "input[0].name"},
		{"broken reference", `[{"type":"function_call","call_id":"call_a"},{"type":"function_call_output","call_id":"call_a"}]`, `[{"type":"function_call","call_id":"fc_a"},{"type":"function_call_output","call_id":"call_a"}]`, "input[1].call_id"},
		{"id collision", `[{"type":"function_call","call_id":"call_a"},{"type":"function_call","call_id":"fc_a"}]`, `[{"type":"function_call","call_id":"fc_a"},{"type":"function_call","call_id":"fc_a"}]`, "input[1].call_id"},
		{"missing system instructions", `[{"role":"system","content":"PRIVATE"}]`, `[{"role":"developer","content":"PRIVATE"}]`, "instructions"},
		{"missing message", `[{"role":"user","content":"PRIVATE"}]`, `[]`, "input[0]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wrap := func(input string) []byte { return []byte(`{"input":` + input + `}`) }
			err := validateMode1RequestIntegrityForAccount(a, wrap(tc.before), wrap(tc.after))
			require.Error(t, err)
			require.True(t, IsAccountProtectionError(err))
			require.Equal(t, tc.field, infraerrors.FromError(err).Metadata["field"])
			require.NotContains(t, err.Error(), "PRIVATE")
		})
	}
}

func TestCodexIntegrityRepairMixedToolResult(t *testing.T) {
	a := protectionTestAccount("a")
	original := []byte(`{"input":[{"role":"tool","tool_call_id":"call_a","content":[{"type":"text","text":"result"},{"type":"input_image","image_url":"image"},{"type":"input_file","file_id":"file"}]}]}`)
	var body map[string]any
	require.NoError(t, json.Unmarshal(original, &body))
	applyCodexOAuthTransform(body, false, false)
	output := body["input"].([]any)[0].(map[string]any)
	converted, err := json.Marshal(output)
	require.NoError(t, err)
	require.JSONEq(t, `{"type":"function_call_output","call_id":"fc_a","output":[{"type":"input_text","text":"result"},{"type":"input_image","image_url":"image"},{"type":"input_file","file_id":"file"}]}`, string(converted))
	actual, err := json.Marshal(body)
	require.NoError(t, err)
	require.NoError(t, validateMode1RequestIntegrityForAccount(a, original, actual))
	output["output"] = "result"
	actual, err = json.Marshal(body)
	require.NoError(t, err)
	require.Error(t, validateMode1RequestIntegrityForAccount(a, original, actual))
}
