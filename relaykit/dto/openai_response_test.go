package dto

import (
	"testing"

	kitutil "github.com/QuantumNous/new-api/relaykit/relayconvert/kitutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatCompletionsStreamResponseChoiceDeltaUnmarshalJSON(t *testing.T) {
	ptr := func(s string) *string { return &s }

	tests := []struct {
		name          string
		input         string
		wantErr       bool
		wantContent   *string
		wantReasoning *string
		wantRole      string
	}{
		{
			name:        "standard string content",
			input:       `{"role":"assistant","content":"hello"}`,
			wantContent: ptr("hello"),
			wantRole:    "assistant",
		},
		{
			name:        "empty string content stays non-nil",
			input:       `{"content":""}`,
			wantContent: ptr(""),
		},
		{
			name:     "null content stays nil",
			input:    `{"role":"assistant","content":null}`,
			wantRole: "assistant",
		},
		{
			name:     "omitted content stays nil",
			input:    `{"role":"assistant"}`,
			wantRole: "assistant",
		},
		{
			name:          "mistral thinking chunk array",
			input:         `{"content":[{"type":"thinking","thinking":[{"type":"text","text":"step 1"}]}]}`,
			wantReasoning: ptr("step 1"),
		},
		{
			name:  "mistral closing empty thinking chunk",
			input: `{"content":[{"type":"thinking","closed":true,"thinking":[]}]}`,
		},
		{
			name:        "mistral text chunk array",
			input:       `{"content":[{"type":"text","text":"final answer"}]}`,
			wantContent: ptr("final answer"),
		},
		{
			name:          "mistral mixed thinking and text chunk array",
			input:         `{"content":[{"type":"thinking","thinking":[{"type":"text","text":"step 1"}]},{"type":"text","text":"final answer"}]}`,
			wantContent:   ptr("final answer"),
			wantReasoning: ptr("step 1"),
		},
		{
			name:          "thinking chunk with string thinking",
			input:         `{"content":[{"type":"thinking","thinking":"raw thought"}]}`,
			wantReasoning: ptr("raw thought"),
		},
		{
			name:          "explicit reasoning_content preserved when array also contains thinking chunk",
			input:         `{"reasoning_content":"explicit","content":[{"type":"thinking","thinking":[{"type":"text","text":"array thought"}]},{"type":"text","text":"answer"}]}`,
			wantContent:   ptr("answer"),
			wantReasoning: ptr("explicit"),
		},
		{
			name:    "non-string non-array content returns error",
			input:   `{"content":123}`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var delta ChatCompletionsStreamResponseChoiceDelta
			err := kitutil.UnmarshalJsonStr(tc.input, &delta)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantRole, delta.Role)
			assert.Equal(t, tc.wantContent, delta.Content)
			assert.Equal(t, tc.wantReasoning, delta.ReasoningContent)
		})
	}
}

func TestOpenAITextResponseMessageGetReasoningContentMistralArray(t *testing.T) {
	const raw = `{
		"id":"resp_1",
		"model":"deepseek-v4-1-flash-1017",
		"choices":[{
			"index":0,
			"message":{
				"role":"assistant",
				"content":[
					{"type":"thinking","closed":true,"thinking":[{"type":"text","text":"step 1"},{"type":"text","text":" step 2"}]},
					{"type":"text","text":"final answer"}
				]
			},
			"finish_reason":"stop"
		}]
	}`
	var resp OpenAITextResponse
	require.NoError(t, kitutil.UnmarshalJsonStr(raw, &resp))
	require.Len(t, resp.Choices, 1)
	assert.Equal(t, "final answer", resp.Choices[0].Message.StringContent())
	assert.Equal(t, "step 1 step 2", resp.Choices[0].Message.GetReasoningContent())
}
