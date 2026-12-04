package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 非交互模式：stdout 只能有回答正文，不夹带 banner 与提示符。
func TestRunOncePrintsOnlyAnswerAndSendsRequest(t *testing.T) {
	var got chatRequest
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	var out bytes.Buffer
	err := runOnce(server.Client(), server.URL, "k-test", "m-test", "be a bot", "hi", &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.String() != "Hello\n" {
		t.Fatalf("stdout must contain only the answer, got %q", out.String())
	}
	if gotAuth != "Bearer k-test" {
		t.Fatalf("authorization header = %q", gotAuth)
	}
	if got.Model != "m-test" || !got.Stream {
		t.Fatalf("model=%q stream=%v", got.Model, got.Stream)
	}
	if len(got.Messages) != 2 ||
		got.Messages[0].Role != "system" || got.Messages[0].Content != "be a bot" ||
		got.Messages[1].Role != "user" || got.Messages[1].Content != "hi" {
		t.Fatalf("messages = %+v", got.Messages)
	}
}

func TestRunOnceEmptySystemFallsBackToDefault(t *testing.T) {
	var got chatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	var out bytes.Buffer
	if err := runOnce(server.Client(), server.URL, "k", "m", "  ", "hi", &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Messages) == 0 || got.Messages[0].Content != defaultSystem {
		t.Fatalf("expected default system prompt, got %+v", got.Messages)
	}
}

func TestRunOncePropagatesHTTPErrorWithoutOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer server.Close()

	var out bytes.Buffer
	err := runOnce(server.Client(), server.URL, "k", "m", "", "hi", &out)
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("expected HTTP 500 error, got %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must stay empty on failure, got %q", out.String())
	}
}

func TestReadQuestionJoinsAndTrims(t *testing.T) {
	q, err := readQuestion(strings.NewReader("  line1\nline2\n\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q != "line1\nline2" {
		t.Fatalf("question = %q", q)
	}
}

func TestStreamChatToCustomWriter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"你\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"好\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	var out bytes.Buffer
	full, err := streamChatTo(&out, server.Client(), server.URL, "k", "m",
		[]Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if full != "你好" || out.String() != "你好" {
		t.Fatalf("full=%q out=%q", full, out.String())
	}
}
