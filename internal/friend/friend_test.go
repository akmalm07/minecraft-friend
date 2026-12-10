package friend

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatInputAndScriptValidation(t *testing.T) {
	chat, ok := parseChat("[10:12:02] [Server thread/INFO]: Player chat: [Not Secure] <Steve> Friend, Jump")
	if !ok || chat != (Chat{Player: "Steve", Request: "Jump"}) {
		t.Fatalf("unexpected parsed chat: %#v, %v", chat, ok)
	}
	for _, line := range []string{
		"[10:12:02] [Server thread/INFO]: System chat: [MinecraftFriend] friend jump",
		"[10:12:02] [Server thread/INFO]: <Steve> just chatting",
	} {
		if _, ok := parseChat(line); ok {
			t.Fatalf("accepted unrelated chat: %q", line)
		}
	}
	for _, step := range []Step{
		{Action: "op"}, {Action: "place", Block: "command_block"}, {Action: "place", Block: "torch", X: 7},
		{Action: "place", Block: "torch keep\nop Steve"}, {Action: "follow", Seconds: 31},
	} {
		if err := (Plan{Steps: []Step{step}}).validate(); err == nil {
			t.Fatalf("accepted invalid step: %#v", step)
		}
	}
}

func TestScriptLibraryPreservesExistingScripts(t *testing.T) {
	library := Library{Dir: t.TempDir()}
	plan := Plan{Name: "greet", Steps: []Step{{Action: "say", Text: "Hello"}}}
	first, err := library.save("Steve", "greet the player", plan, nil)
	if err != nil || first != "greet" {
		t.Fatalf("first save = %q, %v", first, err)
	}
	scripts, err := library.list("Steve")
	if err != nil || len(scripts) != 1 || scripts[0].Plan.Steps[0].Text != "Hello" {
		t.Fatalf("reloaded library = %#v, %v", scripts, err)
	}
	plan.Steps[0].Text = "Hi"
	second, err := library.save("Steve", "say hi", plan, scripts)
	if err != nil || second != "greet-1" {
		t.Fatalf("second save = %q, %v", second, err)
	}
	other, err := library.list("Alex")
	if err != nil || len(other) != 0 {
		t.Fatalf("player library isolation: %#v, %v", other, err)
	}
}

func TestJevRouteChecksCriteriaAndProbability(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			State     map[string]any `json:"state"`
			Questions map[string]struct {
				Type     string            `json:"type"`
				Criteria map[string]string `json:"criteria"`
			} `json:"questions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
			return
		}
		route := input.Questions["route"]
		if r.Header.Get("Authorization") != "Bearer test" || route.Type != "choice" ||
			!strings.Contains(route.Criteria["run-greet"], "greet the player") || route.Criteria["live"] == "" {
			t.Errorf("unexpected Jev request: %#v", input)
		}
		probability := 0.91
		if input.State["request"] == "unclear" {
			probability = 0.41
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"answers": map[string]any{"route": map[string]any{
			"choice": "run-greet", "probabilities": map[string]float64{"run-greet": probability},
		}}})
	}))
	defer server.Close()
	model := NewModels("", "", "", "test", "")
	model.Jev.URL = server.URL
	scripts := []savedScript{{Intent: "greet the player", Plan: Plan{Name: "greet"}}}
	route, err := model.route(context.Background(), "please say hello", Observation{}, scripts)
	if err != nil || route != "run-greet" {
		t.Fatalf("high confidence route = %q, %v", route, err)
	}
	route, err = model.route(context.Background(), "unclear", Observation{}, scripts)
	if err != nil || route != "" {
		t.Fatalf("low confidence route = %q, %v", route, err)
	}
}
