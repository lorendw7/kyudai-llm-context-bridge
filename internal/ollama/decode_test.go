package ollama

// S2-3: what do you return when the provider's response is broken?
// Rules decided by the user on 2026-12-18 (PLAN.md decision log, S2-3):
//   - missing usage keeps the answer, with UsageKnown=false (never 0 as data)
//   - done_reason "length" keeps the answer, with Truncated=true
//   - malformed JSON, another model, done not true and an empty answer each
//     give their own error
//   - unknown fields are ignored, because Ollama adds fields over time
// The bodies are synthetic, shaped like a non-streaming /api/chat response.

import (
	"errors"
	"testing"
)

const model = "qwen3:8b"

const goodBody = `{
  "model": "qwen3:8b",
  "created_at": "2026-12-18T03:00:00.000000Z",
  "message": {"role": "assistant", "content": "The deadline is the 15th."},
  "done": true,
  "done_reason": "stop",
  "total_duration": 812345678,
  "load_duration": 1234567,
  "prompt_eval_count": 42,
  "prompt_eval_duration": 100000000,
  "eval_count": 9,
  "eval_duration": 200000000
}`

func TestDecodeGoodResponse(t *testing.T) {
	got, err := decodeChatResponse([]byte(goodBody), model)
	if err != nil {
		t.Fatalf("decodeChatResponse() error = %v", err)
	}
	want := Reply{
		Content:      "The deadline is the 15th.",
		InputTokens:  42,
		OutputTokens: 9,
		UsageKnown:   true,
		Truncated:    false,
	}
	if got != want {
		t.Fatalf("decodeChatResponse() = %+v, want %+v", got, want)
	}
}

func TestDecodeKeepsAnswerWithoutUsage(t *testing.T) {
	cases := map[string]string{
		"no prompt_eval_count": `{"model":"qwen3:8b","message":{"role":"assistant","content":"Fine."},"done":true,"eval_count":3}`,
		"no eval_count":        `{"model":"qwen3:8b","message":{"role":"assistant","content":"Fine."},"done":true,"prompt_eval_count":12}`,
		"no counts at all":     `{"model":"qwen3:8b","message":{"role":"assistant","content":"Fine."},"done":true}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := decodeChatResponse([]byte(body), model)
			if err != nil {
				t.Fatalf("decodeChatResponse() error = %v, want the answer kept", err)
			}
			if got.Content != "Fine." {
				t.Fatalf("Content = %q, want %q", got.Content, "Fine.")
			}
			if got.UsageKnown {
				t.Fatalf("UsageKnown = true, want false when a count is missing")
			}
			if got.InputTokens != 0 || got.OutputTokens != 0 {
				t.Fatalf("tokens = %d/%d, want 0/0 when usage is unknown", got.InputTokens, got.OutputTokens)
			}
		})
	}
}

// A count that is present and zero is known, unlike a missing count.
func TestDecodeZeroCountIsKnown(t *testing.T) {
	body := `{"model":"qwen3:8b","message":{"role":"assistant","content":"Hi."},"done":true,"prompt_eval_count":0,"eval_count":2}`
	got, err := decodeChatResponse([]byte(body), model)
	if err != nil {
		t.Fatalf("decodeChatResponse() error = %v", err)
	}
	if !got.UsageKnown || got.InputTokens != 0 || got.OutputTokens != 2 {
		t.Fatalf("decodeChatResponse() = %+v, want known usage 0/2", got)
	}
}

func TestDecodeMarksTruncatedAnswer(t *testing.T) {
	body := `{"model":"qwen3:8b","message":{"role":"assistant","content":"The deadline is"},"done":true,"done_reason":"length","prompt_eval_count":42,"eval_count":4}`
	got, err := decodeChatResponse([]byte(body), model)
	if err != nil {
		t.Fatalf("decodeChatResponse() error = %v, want the cut answer kept", err)
	}
	if !got.Truncated || got.Content != "The deadline is" {
		t.Fatalf("decodeChatResponse() = %+v, want Truncated with the partial text", got)
	}
}

func TestDecodeDoneReasonOtherThanLengthIsNotTruncated(t *testing.T) {
	for _, reason := range []string{`"stop"`, `""`} {
		body := `{"model":"qwen3:8b","message":{"role":"assistant","content":"Ok."},"done":true,"done_reason":` + reason + `}`
		got, err := decodeChatResponse([]byte(body), model)
		if err != nil {
			t.Fatalf("done_reason %s: error = %v", reason, err)
		}
		if got.Truncated {
			t.Fatalf("done_reason %s: Truncated = true, want false", reason)
		}
	}
}

func TestDecodeRejectsBrokenResponses(t *testing.T) {
	cases := []struct {
		name string
		body string
		want error
	}{
		{"not JSON", `model: qwen3:8b`, ErrMalformedResponse},
		{"empty body", ``, ErrMalformedResponse},
		{"cut in the middle", `{"model":"qwen3:8b","message":{"role":"assist`, ErrMalformedResponse},
		{"JSON array", `[]`, ErrMalformedResponse},
		{"count is a string", `{"model":"qwen3:8b","message":{"role":"assistant","content":"Ok."},"done":true,"eval_count":"9"}`, ErrMalformedResponse},
		{"negative count", `{"model":"qwen3:8b","message":{"role":"assistant","content":"Ok."},"done":true,"prompt_eval_count":-1,"eval_count":2}`, ErrMalformedResponse},
		{"role is not assistant", `{"model":"qwen3:8b","message":{"role":"user","content":"Ok."},"done":true}`, ErrMalformedResponse},
		{"another model", `{"model":"llama3:8b","message":{"role":"assistant","content":"Ok."},"done":true}`, ErrModelMismatch},
		{"model differs only in case", `{"model":"Qwen3:8b","message":{"role":"assistant","content":"Ok."},"done":true}`, ErrModelMismatch},
		{"model missing", `{"message":{"role":"assistant","content":"Ok."},"done":true}`, ErrModelMismatch},
		{"done false", `{"model":"qwen3:8b","message":{"role":"assistant","content":"Ok."},"done":false}`, ErrIncomplete},
		{"done missing", `{"model":"qwen3:8b","message":{"role":"assistant","content":"Ok."}}`, ErrIncomplete},
		{"content empty", `{"model":"qwen3:8b","message":{"role":"assistant","content":""},"done":true}`, ErrEmptyAnswer},
		{"content only spaces", `{"model":"qwen3:8b","message":{"role":"assistant","content":" \n\t"},"done":true}`, ErrEmptyAnswer},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeChatResponse([]byte(tc.body), model)
			if !errors.Is(err, tc.want) {
				t.Fatalf("decodeChatResponse() error = %v, want %v", err, tc.want)
			}
			if got != (Reply{}) {
				t.Fatalf("decodeChatResponse() = %+v, want the zero Reply with an error", got)
			}
		})
	}
}

// Unknown fields must not break decoding: Ollama adds fields over time, and
// thinking text (if a model sends any despite think:false) is not the answer.
func TestDecodeIgnoresUnknownFields(t *testing.T) {
	body := `{"model":"qwen3:8b","message":{"role":"assistant","content":"Ok.","thinking":"hidden","tool_calls":[]},"done":true,"brand_new_field":{"x":1}}`
	got, err := decodeChatResponse([]byte(body), model)
	if err != nil {
		t.Fatalf("decodeChatResponse() error = %v", err)
	}
	if got.Content != "Ok." {
		t.Fatalf("Content = %q, want %q", got.Content, "Ok.")
	}
}

// The answer is returned exactly as sent: no trimming, no rewriting.
func TestDecodeKeepsContentExactly(t *testing.T) {
	body := `{"model":"qwen3:8b","message":{"role":"assistant","content":"  Line one.\nLine two.  "},"done":true}`
	got, err := decodeChatResponse([]byte(body), model)
	if err != nil {
		t.Fatalf("decodeChatResponse() error = %v", err)
	}
	if got.Content != "  Line one.\nLine two.  " {
		t.Fatalf("Content = %q, want it unchanged", got.Content)
	}
}
