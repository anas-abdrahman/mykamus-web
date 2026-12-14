package feature_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/modules/integrations/claude"
	"app/services"
)

// fakeClaude stands in for the API: it keeps what was asked and answers with the reply given.
func fakeClaude(t *testing.T, stopReason, reply string, asked *map[string]any) *claude.Assistant {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, asked); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_1", "type": "message", "role": "assistant", "model": claude.Model,
			"stop_reason": stopReason,
			"content":     []any{map[string]any{"type": "text", "text": reply}},
			"usage":       map[string]any{"input_tokens": 100, "output_tokens": 50},
		})
	}))
	t.Cleanup(server.Close)
	return claude.New("test-key", option.WithBaseURL(server.URL), option.WithMaxRetries(0))
}

func TestAssistantReadsTheProposal(t *testing.T) {
	var asked map[string]any
	helper := fakeClaude(t, "end_turn", `{"malay":"buku","english":"book","word_type":"noun","root":"ك ت ب",`+
		`"plural":"كُتُبٌ","examples":[],"notes":""}`, &asked)

	answer, err := helper.Suggest(t.Context(), claude.Word{Arabic: "كِتَابٌ"})
	if err != nil {
		t.Fatal(err)
	}
	if answer.Suggestion.Root != "ك ت ب" || answer.InputTokens != 100 || answer.OutputTokens != 50 {
		t.Fatalf("read %+v", answer)
	}
	if asked["model"] != claude.Model || asked["fallbacks"] != "default" || asked["output_config"] == nil {
		t.Fatalf("asked %v", asked)
	}
}

func TestAssistantRefusedOrCutOff(t *testing.T) {
	for reason, want := range map[string]error{"refusal": claude.ErrDeclined, "max_tokens": claude.ErrIncomplete} {
		var asked map[string]any
		_, err := fakeClaude(t, reason, "", &asked).Suggest(t.Context(), claude.Word{Arabic: "كِتَابٌ"})
		if err != want {
			t.Fatalf("%s: %v", reason, err)
		}
	}
}

func TestAssistantNamesWhatTheOwnerMustFix(t *testing.T) {
	cases := []struct {
		status  int
		message string
		want    error
	}{
		{400, "Your credit balance is too low to access the Anthropic API.", claude.ErrNoCredit},
		{401, "invalid x-api-key", claude.ErrBadKey},
	}
	for _, c := range cases {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(c.status)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"type": "error", "error": map[string]any{"type": "invalid_request_error", "message": c.message},
			})
		}))
		helper := claude.New("test-key", option.WithBaseURL(server.URL), option.WithMaxRetries(0))
		_, err := helper.Suggest(t.Context(), claude.Word{Arabic: "كِتَابٌ"})
		server.Close()
		if !errors.Is(err, c.want) {
			t.Fatalf("%d: %v", c.status, err)
		}
	}
}

func TestAssistantWithoutAKey(t *testing.T) {
	if claude.New("").Enabled() {
		t.Fatal("enabled without a key")
	}
}

func TestStaffAskTheAssistant(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)
	question := url.Values{"id": {"1"}, "arabic": {"كِتَابٌ"}}

	// Switched off until there is a key.
	post(t, admin, "/admin/assist", question, 404)

	var asked map[string]any
	services.From(client.Context()).Assistant = fakeClaude(t, "end_turn", `{"malay":"buku","english":"book",`+
		`"word_type":"noun","root":"","plural":"","examples":[],"notes":""}`, &asked)

	response := admin.Post("/admin/assist", question)
	want(t, 200, response.Status, response.Body)
	contains(t, response.Body, `"malay":"buku"`)
	post(t, staff(client, models.Learner), "/admin/assist", question, 403)

	// The proposal is recorded, and the dictionary is as it was.
	count, err := repository.Queries(client.Context()).CountRecentSuggestions(client.Context())
	if err != nil || count != 1 {
		t.Fatalf("%d suggestions (%v)", count, err)
	}
	open, err := repository.Queries(client.Context()).ListOpenRevisions(client.Context(), 1)
	if err != nil || len(open) != 0 {
		t.Fatalf("asking opened a draft: %v (%v)", []queries.KnowledgeRevision(open), err)
	}
}
