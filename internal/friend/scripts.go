package friend

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const maxSteps = 8

var scriptName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
var playerName = regexp.MustCompile(`^[A-Za-z0-9_]{3,16}$`)

type Step struct {
	Action  string `json:"action"`
	Text    string `json:"text"`
	Block   string `json:"block"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Z       int    `json:"z"`
	Seconds int    `json:"seconds"`
	Count   int    `json:"count"`
}

type Plan struct {
	Name  string `json:"name"`
	Reply string `json:"reply"`
	Steps []Step `json:"steps"`
}

func (p Plan) validate() error {
	if len(p.Steps) > maxSteps || len(p.Reply) > 300 {
		return errors.New("script exceeds the size limit")
	}
	for _, step := range p.Steps {
		switch step.Action {
		case "come", "jump", "starter", "setspawn":
		case "gather":
			if step.Count < 1 || step.Count > 32 {
				return errors.New("gather requires 1–32 logs")
			}
		case "say":
			if len(step.Text) == 0 || len(step.Text) > 240 {
				return errors.New("say requires a short message")
			}
		case "wait", "follow", "guard":
			if step.Seconds < 1 || step.Seconds > 30 {
				return errors.New("duration must be 1–30 seconds")
			}
		case "place":
			switch step.Block {
			case "torch", "oak_planks", "cobblestone", "glass", "white_wool":
			default:
				return errors.New("unsupported block")
			}
			for _, offset := range []int{step.X, step.Y, step.Z} {
				if offset < -6 || offset > 6 {
					return errors.New("placement must be within six blocks on each axis")
				}
			}
		default:
			return fmt.Errorf("unknown script action %q", step.Action)
		}
	}
	return nil
}

type savedScript struct {
	Intent string `json:"intent"`
	Plan   Plan   `json:"plan"`
}

type Library struct{ Dir string }

func (l Library) list(player string) ([]savedScript, error) {
	dir := filepath.Join(l.Dir, strings.ToLower(player))
	files, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	scripts := make([]savedScript, 0, len(files))
	for _, file := range files {
		name := strings.TrimSuffix(file.Name(), ".json")
		if file.IsDir() || name == file.Name() || !scriptName.MatchString(name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, file.Name()))
		if err != nil {
			return nil, err
		}
		var saved savedScript
		if len(data) <= 12000 && json.Unmarshal(data, &saved) == nil && saved.Plan.Name == name &&
			len(saved.Plan.Steps) > 0 && saved.Plan.validate() == nil {
			scripts = append(scripts, saved)
		}
	}
	return scripts, nil
}

func (l Library) save(player, intent string, plan Plan, existing []savedScript) (string, error) {
	if len(existing) >= 64 {
		return "", errors.New("script library is full")
	}
	if err := plan.validate(); err != nil {
		return "", err
	}
	name := plan.Name
	if !scriptName.MatchString(name) {
		name = "learned-task"
	}
	dir := filepath.Join(l.Dir, strings.ToLower(player))
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".draft-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	for suffix := 0; ; suffix++ {
		plan.Name = name
		if suffix > 0 {
			plan.Name = fmt.Sprintf("%.27s-%d", name, suffix)
		}
		target := filepath.Join(dir, plan.Name+".json")
		if _, err = os.Stat(target); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			tmp.Close()
			return "", err
		}
		err = json.NewEncoder(tmp).Encode(savedScript{Intent: intent, Plan: plan})
		if closeErr := tmp.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return "", err
		}
		return plan.Name, os.Rename(tmp.Name(), target)
	}
}

func (p Plan) actions() ([]Action, error) {
	var actions []Action
	for _, step := range p.Steps {
		switch step.Action {
		case "say":
			actions = append(actions, Action{Kind: "say", Target: step.Text})
		case "jump":
			actions = append(actions, Action{Kind: "jump"})
		case "wait":
			for left := step.Seconds; left > 0; left -= 15 {
				actions = append(actions, Action{Kind: "wait", Count: min(left, 15)})
			}
		default:
			return nil, fmt.Errorf("saved script uses retired action %q", step.Action)
		}
	}
	for _, action := range actions {
		if err := action.validate(); err != nil {
			return nil, err
		}
	}
	return actions, nil
}

func normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}
