package friend

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestChatInputAndActionValidation(t *testing.T) {
	for _, line := range []string{
		"Player chat: [Not Secure] <Steve> friend pause",
		"[Not Secure] <Steve> friend pause",
		"<Steve> friend pause",
	} {
		chat, ok := parseChat("[10:12:02] [Server thread/INFO]: " + line)
		if !ok || chat != (Chat{Player: "Steve", Request: "friend pause"}) {
			t.Errorf("parsed %q as %#v, %v", line, chat, ok)
		}
	}
	if _, ok := parseChat("[10:12:02] [Server thread/INFO]: System chat: <MinecraftFriend> hello"); ok {
		t.Fatal("accepted the companion's own broadcast as player chat")
	}
	for _, action := range []Action{
		{Kind: "op"}, {Kind: "place", Item: "stone\nsay", Target: "1,2,3"},
		{Kind: "break", Target: "1,2,3\n"}, {Kind: "attack", Target: "e1", Count: 4},
		{Kind: "craft", Count: 3}, {Kind: "say", Target: "hi\nhelp"},
	} {
		if action.validate() == nil {
			t.Fatalf("accepted invalid action: %#v", action)
		}
	}
	var schema map[string]any
	if json.Unmarshal([]byte(decisionSchema), &schema) != nil {
		t.Fatal("decision schema is invalid JSON")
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
	if err != nil || len(scripts) != 1 {
		t.Fatalf("reloaded library = %#v, %v", scripts, err)
	}
	actions, err := scripts[0].Plan.actions()
	if err != nil || len(actions) != 1 || actions[0].Target != "Hello" {
		t.Fatalf("mapped old script = %#v, %v", actions, err)
	}
	plan.Steps[0] = Step{Action: "place", Block: "torch"}
	if _, err := plan.actions(); err == nil {
		t.Fatal("replay allowed privileged placement")
	}
}

func TestMindPersistsAndRetrievesRelevantNotes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mind.json")
	m, err := loadMind(path)
	if err != nil {
		t.Fatal(err)
	}
	m.Intentions.Goal = "Scout the hills"
	m.hear("Alex", "Look for me at Lantern Cove")
	m.remember(Note{"relationship", "Alex", "Alex returned my lost map", 4})
	for i := range 70 {
		m.remember(Note{"knowledge", "sand", strings.Repeat("sand ", i%10+1), 2})
	}
	if err := m.save(path); err != nil {
		t.Fatal(err)
	}
	got, err := loadMind(path)
	if err != nil {
		t.Fatal(err)
	}
	notes := got.recall("Alex Lantern Cove")
	if got.Intentions.Goal != m.Intentions.Goal || got.Chat[0].Speaker != "Alex" || notes[0].Subject != "Alex" {
		t.Fatalf("lost persistent context: %#v %#v", got.Intentions, notes)
	}
}

func TestPracticeRequiresRepeatedSuccessfulParameterizableSequences(t *testing.T) {
	m, err := loadMind(filepath.Join(t.TempDir(), "mind.json"))
	if err != nil {
		t.Fatal(err)
	}
	m.practice("cut wood", []Action{{Kind: "walk", Target: "1,2,3"}, {Kind: "break", Target: "4,5,6"}})
	m.practice("cut wood", []Action{{Kind: "walk", Target: "2,3,4"}, {Kind: "break", Target: "5,6,7"}})
	if len(m.skills("cut wood")) != 0 {
		t.Fatal("promoted skill early")
	}
	m.practice("cut wood", []Action{{Kind: "walk", Target: "3,4,5"}, {Kind: "break", Target: "6,7,8"}})
	skills := m.skills("cut wood")
	if len(skills) != 1 {
		t.Fatalf("got %d promoted skills", len(skills))
	}
	actions, err := m.bind(skills[0].Name, []string{"9,9,9", "8,8,8"})
	if err != nil || len(actions) != 2 || actions[1].Target != "8,8,8" {
		t.Fatalf("bind = %v, %v", actions, err)
	}
	if _, err := m.bind(skills[0].Name, []string{"e123", "8,8,8"}); err == nil {
		t.Fatal("accepted entity handle for block position")
	}
}
