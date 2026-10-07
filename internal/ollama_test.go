package internal

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

// linesToStream joins stream objects into one newline delimited body.
func linesToStream(t *testing.T, objs ...string) string {
	t.Helper()
	return strings.Join(objs, "\n") + "\n"
}

func TestDecodeStreamGlmThinkingField(t *testing.T) {
	body := linesToStream(t,
		`{"model":"glm-5.3-flash","response":"","thinking":"The user just typed \"1+1\". This is a simple arithmetic question. The answer is 2.\n\nThis is a very short, casual question. The response should be brief and direct. No need for explanations, headers, or lengthy formatting. Just answer the question.\n\nThe answer is 2.","done":false}`,
		`{"model":"glm-5.3-flash","response":"**2**","done":false}`,
		`{"model":"glm-5.3-flash","response":"\n\n1","done":false}`,
		`{"model":"glm-5.3-flash","response":" +","done":false}`,
		`{"model":"glm-5.3-flash","response":" 1 =","done":false}`,
		`{"model":"glm-5.3-flash","response":" 2","done":false}`,
		`{"model":"glm-5.3-flash","response":"","done":true,"done_reason":"stop","total_duration":725818837,"prompt_eval_count":15,"prompt_eval_cached_count":0,"eval_count":84}`,
	)
	output, intermediate, final, err := decodeStream(strings.NewReader(body))
	if err != nil {
		t.Fatalf("decodeStream returned error %v", err)
	}
	wantIntermediate := "The user just typed \"1+1\". This is a simple arithmetic question. The answer is 2.\n\nThis is a very short, casual question. The response should be brief and direct. No need for explanations, headers, or lengthy formatting. Just answer the question.\n\nThe answer is 2."
	if intermediate != wantIntermediate {
		t.Errorf("intermediate = %q, want %q", intermediate, wantIntermediate)
	}
	wantOutput := "**2**\n\n1 + 1 = 2"
	if output != wantOutput {
		t.Errorf("output = %q, want %q", output, wantOutput)
	}
	if final == nil {
		t.Fatal("final stream object is nil")
	}
	stats := ConvertStats(final)
	if stats == nil {
		t.Fatal("ConvertStats returned nil")
	}
	if stats.TotalDurationMs == nil || *stats.TotalDurationMs != 726 {
		t.Errorf("total_duration_ms = %v, want 726", stats.TotalDurationMs)
	}
	if stats.PromptEvalCount == nil || *stats.PromptEvalCount != 15 {
		t.Errorf("prompt_eval_count = %v, want 15", stats.PromptEvalCount)
	}
	if stats.PromptEvalCachedCount == nil || *stats.PromptEvalCachedCount != 0 {
		t.Errorf("prompt_eval_cached_count = %v, want 0", stats.PromptEvalCachedCount)
	}
	if stats.EvalCount == nil || *stats.EvalCount != 84 {
		t.Errorf("eval_count = %v, want 84", stats.EvalCount)
	}
	if stats.LoadDurationMs != nil {
		t.Errorf("load_duration_ms = %v, want nil", stats.LoadDurationMs)
	}
	if stats.PromptEvalDurationMs != nil {
		t.Errorf("prompt_eval_duration_ms = %v, want nil", stats.PromptEvalDurationMs)
	}
	if stats.EvalDurationMs != nil {
		t.Errorf("eval_duration_ms = %v, want nil", stats.EvalDurationMs)
	}
	if stats.TokensPerSecond != nil {
		t.Errorf("tokens_per_second = %v, want nil", stats.TokensPerSecond)
	}
}

func TestDecodeStreamOrnithInlineThink(t *testing.T) {
	body := linesToStream(t,
		`{"model":"ornith1.5-9B-Q4KM:latest","response":"The user is asking a simple arithmetic question: 1+1.\n\nThe answer is 2.\n\nThis is a very simple question, so I should give a direct, clear answer.\n","done":false}`,
		`{"model":"ornith1.5-9B-Q4KM:latest","response":"</think>","done":false}`,
		`{"model":"ornith1.5-9B-Q4KM:latest","response":"\n\n1","done":false}`,
		`{"model":"ornith1.5-9B-Q4KM:latest","response":" +","done":false}`,
		`{"model":"ornith1.5-9B-Q4KM:latest","response":" 1 =","done":false}`,
		`{"model":"ornith1.5-9B-Q4KM:latest","response":" 2","done":false}`,
		`{"model":"ornith1.5-9B-Q4KM:latest","response":"","done":true,"total_duration":15160241568,"load_duration":14368734531,"prompt_eval_count":13,"prompt_eval_duration":155426000,"eval_count":50,"eval_duration":627322000}`,
	)
	output, intermediate, final, err := decodeStream(strings.NewReader(body))
	if err != nil {
		t.Fatalf("decodeStream returned error %v", err)
	}
	wantIntermediate := "The user is asking a simple arithmetic question: 1+1.\n\nThe answer is 2.\n\nThis is a very simple question, so I should give a direct, clear answer.\n"
	if intermediate != wantIntermediate {
		t.Errorf("intermediate = %q, want %q", intermediate, wantIntermediate)
	}
	wantOutput := "\n\n1 + 1 = 2"
	if output != wantOutput {
		t.Errorf("output = %q, want %q", output, wantOutput)
	}
	stats := ConvertStats(final)
	if stats == nil {
		t.Fatal("ConvertStats returned nil")
	}
	if stats.TotalDurationMs == nil || *stats.TotalDurationMs != 15161 {
		t.Errorf("total_duration_ms = %v, want 15161", stats.TotalDurationMs)
	}
	if stats.LoadDurationMs == nil || *stats.LoadDurationMs != 14369 {
		t.Errorf("load_duration_ms = %v, want 14369", stats.LoadDurationMs)
	}
	if stats.PromptEvalCount == nil || *stats.PromptEvalCount != 13 {
		t.Errorf("prompt_eval_count = %v, want 13", stats.PromptEvalCount)
	}
	if stats.PromptEvalDurationMs == nil || *stats.PromptEvalDurationMs != 156 {
		t.Errorf("prompt_eval_duration_ms = %v, want 156", stats.PromptEvalDurationMs)
	}
	if stats.EvalCount == nil || *stats.EvalCount != 50 {
		t.Errorf("eval_count = %v, want 50", stats.EvalCount)
	}
	if stats.EvalDurationMs == nil || *stats.EvalDurationMs != 628 {
		t.Errorf("eval_duration_ms = %v, want 628", stats.EvalDurationMs)
	}
	if stats.TokensPerSecond == nil {
		t.Fatal("tokens_per_second is nil")
	}
	wantTps := float64(50) / float64(627322000) * 1e9
	if math.Abs(*stats.TokensPerSecond-wantTps) > 1e-9 {
		t.Errorf("tokens_per_second = %v, want %v", *stats.TokensPerSecond, wantTps)
	}
}

func TestDecodeStreamSplitMidstream(t *testing.T) {
	body := linesToStream(t,
		`{"response":"<th","done":false}`,
		`{"response":"ink>plan","done":false}`,
		`{"response":"</th","done":false}`,
		`{"response":"ink>answer","done":false}`,
		`{"response":"","done":true,"eval_count":1,"eval_duration":1000000000}`,
	)
	output, intermediate, _, err := decodeStream(strings.NewReader(body))
	if err != nil {
		t.Fatalf("decodeStream returned error %v", err)
	}
	if intermediate != "plan" {
		t.Errorf("intermediate = %q, want %q", intermediate, "plan")
	}
	if output != "answer" {
		t.Errorf("output = %q, want %q", output, "answer")
	}
}

func TestDecodeStreamUnclosedThinkKeepsIntermediate(t *testing.T) {
	body := linesToStream(t,
		`{"response":"<think>","done":false}`,
		`{"response":"deliberating","done":false}`,
		`{"response":"","done":true,"eval_count":1,"eval_duration":1000000000}`,
	)
	output, intermediate, _, err := decodeStream(strings.NewReader(body))
	if err != nil {
		t.Fatalf("decodeStream returned error %v", err)
	}
	if intermediate != "deliberating" {
		t.Errorf("intermediate = %q, want %q", intermediate, "deliberating")
	}
	if output != "" {
		t.Errorf("output = %q, want empty", output)
	}
}

func TestDecodeStreamNoTagIsAllOutput(t *testing.T) {
	body := linesToStream(t,
		`{"response":"plain answer","done":false}`,
		`{"response":"","done":true,"eval_count":2,"eval_duration":1000000000}`,
	)
	output, intermediate, _, err := decodeStream(strings.NewReader(body))
	if err != nil {
		t.Fatalf("decodeStream returned error %v", err)
	}
	if intermediate != "" {
		t.Errorf("intermediate = %q, want empty", intermediate)
	}
	if output != "plain answer" {
		t.Errorf("output = %q, want %q", output, "plain answer")
	}
}

func TestDecodeStreamStopsOnErrorField(t *testing.T) {
	body := linesToStream(t,
		`{"response":"partial","done":false}`,
		`{"error":"boom","done":false}`,
	)
	output, intermediate, _, err := decodeStream(strings.NewReader(body))
	if err == nil {
		t.Fatal("decodeStream returned nil error, want error")
	}
	if err.Error() != "boom" {
		t.Errorf("error = %q, want %q", err.Error(), "boom")
	}
	if output != "partial" {
		t.Errorf("output = %q, want %q", output, "partial")
	}
	if intermediate != "" {
		t.Errorf("intermediate = %q, want empty", intermediate)
	}
}

func TestConvertStatsRoundingAndOmission(t *testing.T) {
	final := map[string]any{
		"total_duration": json.Number("1000001"),
		"eval_count":     json.Number("3"),
		"eval_duration":  json.Number("1500000000"),
	}
	stats := ConvertStats(final)
	if stats == nil {
		t.Fatal("ConvertStats returned nil")
	}
	if stats.TotalDurationMs == nil || *stats.TotalDurationMs != 2 {
		t.Errorf("total_duration_ms = %v, want 2", stats.TotalDurationMs)
	}
	if stats.EvalCount == nil || *stats.EvalCount != 3 {
		t.Errorf("eval_count = %v, want 3", stats.EvalCount)
	}
	if stats.EvalDurationMs == nil || *stats.EvalDurationMs != 1500 {
		t.Errorf("eval_duration_ms = %v, want 1500", stats.EvalDurationMs)
	}
	if stats.TokensPerSecond == nil {
		t.Fatal("tokens_per_second is nil")
	}
	if math.Abs(*stats.TokensPerSecond-2.0) > 1e-9 {
		t.Errorf("tokens_per_second = %v, want 2", *stats.TokensPerSecond)
	}
	if stats.LoadDurationMs != nil {
		t.Errorf("load_duration_ms = %v, want nil", stats.LoadDurationMs)
	}
	if stats.PromptEvalCount != nil {
		t.Errorf("prompt_eval_count = %v, want nil", stats.PromptEvalCount)
	}
	if stats.PromptEvalCachedCount != nil {
		t.Errorf("prompt_eval_cached_count = %v, want nil", stats.PromptEvalCachedCount)
	}
	if stats.PromptEvalDurationMs != nil {
		t.Errorf("prompt_eval_duration_ms = %v, want nil", stats.PromptEvalDurationMs)
	}
}

func TestConvertStatsNilAndEmpty(t *testing.T) {
	if ConvertStats(nil) != nil {
		t.Error("ConvertStats(nil) is not nil")
	}
	if ConvertStats(map[string]any{}) != nil {
		t.Error("ConvertStats(empty map) is not nil")
	}
	if ConvertStats(map[string]any{"done": true}) != nil {
		t.Error("ConvertStats(no stat keys) is not nil")
	}
}
