package friend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Controller struct {
	World   *World
	Models  *Models
	Library Library
	Owner   string
}

const help = "Try friend follow me, friend guard, friend bring me 16 logs, or friend stop. You can also ask a Minecraft question or describe a goal."

var logRequest = regexp.MustCompile(`^(?:bring me|gather|collect|get me) ([0-9]{1,3}) logs?$`)
var politePrefix = regexp.MustCompile(`^(?:(?:can|could|would) you |please )+`)

func commandRequest(request string) string {
	request = strings.TrimRight(request, ".!?")
	return strings.TrimSuffix(politePrefix.ReplaceAllString(request, ""), " please")
}

func (c Controller) Serve(ctx context.Context, chats <-chan Chat) {
	done := make(chan struct{}, 1)
	var active string
	var cancel context.CancelFunc
	defer func() {
		if cancel != nil {
			cancel()
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case <-done:
			cancel()
			cancel, active = nil, ""
		case chat, ok := <-chats:
			if !ok {
				return
			}
			if c.Owner != "" && !strings.EqualFold(c.Owner, chat.Player) {
				continue
			}
			request := normalize(chat.Request)
			switch commandRequest(request) {
			case "", "help":
				c.say(ctx, chat.Player, help)
				continue
			case "stop", "stop following", "stay here", "wait here":
				if strings.EqualFold(active, chat.Player) {
					cancel()
				}
				if _, err := c.World.Native(ctx, chat.Player, "stop", 0); err != nil {
					c.say(ctx, chat.Player, err.Error())
					continue
				}
				c.say(ctx, chat.Player, "I’ll stay here.")
				continue
			case "status":
				status, err := c.World.Native(ctx, chat.Player, "status", 0)
				if err != nil {
					status = err.Error()
				}
				c.say(ctx, chat.Player, status+". Jev "+enabled(c.Models.Jev.Key)+", "+c.Models.Provider()+".")
				continue
			}
			if active != "" {
				c.say(ctx, chat.Player, "I’m busy. Try friend stop to cancel your current task.")
				continue
			}
			active = chat.Player
			task, stop := context.WithTimeout(ctx, 2*time.Minute)
			cancel = stop
			go func() {
				defer func() { done <- struct{}{} }()
				if err := c.handle(task, chat); err != nil && !errors.Is(err, context.Canceled) {
					log.Printf("task failed: %v", err)
					c.say(ctx, chat.Player, "Task stopped: "+err.Error())
				}
			}()
		}
	}
}

func enabled(key string) string {
	if key != "" {
		return "configured"
	}
	return "unconfigured"
}

func (c Controller) say(ctx context.Context, player, text string) {
	if text == "" {
		return
	}
	if err := c.World.Say(ctx, player, text); err != nil && ctx.Err() == nil {
		log.Printf("chat reply failed: %v", err)
	}
}

func (c Controller) handle(ctx context.Context, chat Chat) error {
	request := normalize(chat.Request)
	player := chat.Player
	if len(request) > 256 {
		return errors.New("please keep requests under 256 bytes")
	}
	var action, reply string
	var count int
	direct := commandRequest(request)
	switch direct {
	case "come", "come here", "follow me", "come with me", "stick with me":
		action, reply = "follow", "I’m coming with you."
	case "jump":
		action, reply = "jump", "There we go."
	case "guard", "guard me", "watch my back", "protect me":
		action, reply = "guard", "I’ll watch your back."
	default:
		if match := logRequest.FindStringSubmatch(direct); match != nil {
			count, _ = strconv.Atoi(match[1])
			action, reply = "gather", fmt.Sprintf("I’ll look for %d logs and bring them back.", count)
		}
	}
	if action != "" {
		if _, err := c.World.Native(ctx, player, action, count); err != nil {
			return err
		}
		log.Printf("route=native action=%s generative_calls=0", action)
		c.say(ctx, player, reply)
		return nil
	}
	if payload, ok := strings.CutPrefix(chat.Request, "say "); ok {
		return c.World.Step(ctx, player, Step{Action: "say", Text: payload})
	}
	scripts, err := c.Library.list(player)
	if err != nil {
		log.Printf("script library is unavailable: %v", err)
		return errors.New("script library is unavailable")
	}
	if request == "scripts" {
		var names []string
		for _, script := range scripts {
			names = append(names, script.Plan.Name)
		}
		if len(names) == 0 {
			c.say(ctx, player, "No scripts saved yet. Try friend learn TASK.")
		} else {
			for start := 0; start < len(names); start += 6 {
				c.say(ctx, player, "Saved: "+strings.Join(names[start:min(start+6, len(names))], ", "))
			}
		}
		return nil
	}
	if name, ok := strings.CutPrefix(request, "run "); ok {
		for _, script := range scripts {
			if script.Plan.Name == name {
				return c.run(ctx, player, script.Plan)
			}
		}
		return errors.New("script not found, try friend scripts")
	}

	mode, goal := "", chat.Request
	if prefix, rest, ok := strings.Cut(chat.Request, " "); ok {
		switch strings.ToLower(prefix) {
		case "learn":
			mode, goal = "script", strings.TrimSpace(rest)
		case "ask":
			mode, goal = "reply", strings.TrimSpace(rest)
		case "live":
			mode, goal = "live", strings.TrimSpace(rest)
		}
	}
	var world *Observation
	if mode == "" {
		for _, script := range scripts {
			if normalize(script.Intent) == request {
				return c.run(ctx, player, script.Plan)
			}
		}
		if c.Models.Jev.Key != "" {
			observation := c.World.Observe(ctx, player)
			world = &observation
			mode, err = c.Models.route(ctx, request, observation, candidates(request, scripts))
			if err != nil {
				log.Printf("Jev unavailable: %v", err)
			}
		}
		if name, ok := strings.CutPrefix(mode, "run-"); ok {
			for _, script := range scripts {
				if script.Plan.Name == name {
					return c.run(ctx, player, script.Plan)
				}
			}
		}
		if mode == "" {
			mode = "script"
			if strings.HasSuffix(request, "?") {
				mode = "reply"
			}
		}
	}
	if strings.TrimSpace(goal) == "" {
		return errors.New("give me a question or goal")
	}
	c.say(ctx, player, "Working in "+mode+" mode.")
	if mode == "live" {
		return c.live(ctx, player, goal)
	}
	if world == nil {
		observation := c.World.Observe(ctx, player)
		world = &observation
	}
	plan, err := c.Models.plan(ctx, mode, goal, *world, "")
	if err != nil {
		return err
	}
	if mode == "reply" || len(plan.Steps) == 0 {
		c.say(ctx, player, plan.Reply)
		return nil
	}
	c.announce(ctx, player, plan.Reply, plan.Steps)
	if err := c.execute(ctx, player, plan.Steps); err != nil {
		return err
	}
	name, err := c.Library.save(player, goal, plan, scripts)
	if err != nil {
		log.Printf("could not save completed script: %v", err)
		return errors.New("actions completed, but the script could not be saved")
	}
	c.say(ctx, player, "Saved "+name+". Replay with friend run "+name+".")
	return nil
}

func (c Controller) run(ctx context.Context, player string, plan Plan) error {
	log.Print("route=script-replay generative_calls=0")
	c.say(ctx, player, "Running saved script "+plan.Name+".")
	return c.execute(ctx, player, plan.Steps)
}

func (c Controller) execute(ctx context.Context, player string, steps []Step) error {
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := c.World.Step(ctx, player, step); err != nil {
			return fmt.Errorf("%s: %w", step.Action, err)
		}
	}
	return nil
}

func (c Controller) announce(ctx context.Context, player, reply string, steps []Step) {
	for _, step := range steps {
		if step.Action == "say" && strings.Contains(normalize(reply), normalize(step.Text)) {
			return
		}
	}
	c.say(ctx, player, reply)
}

func (c Controller) live(ctx context.Context, player, goal string) error {
	var feedback string
	var lastCompleted *Step
	for turn := 0; turn < 4; turn++ {
		plan, err := c.Models.plan(ctx, "live", goal, c.World.Observe(ctx, player), feedback)
		if err != nil {
			return err
		}
		replies := slices.Clone(plan.Steps)
		if lastCompleted != nil {
			replies = append(replies, *lastCompleted)
		}
		c.announce(ctx, player, plan.Reply, replies)
		if len(plan.Steps) == 0 {
			return nil
		}
		if len(plan.Steps) != 1 {
			return errors.New("live mode requires one action per decision")
		}
		step := plan.Steps[0]
		// Each tactical turn gets fresh sensor data soon enough to change course.
		step.Seconds = min(step.Seconds, 8)
		if step.Action == "say" && lastCompleted != nil && lastCompleted.Action == "say" && lastCompleted.Text == step.Text {
			c.say(ctx, player, "I already said that.")
			return nil
		}
		action, _ := json.Marshal(step)
		if err := c.execute(ctx, player, []Step{step}); err != nil {
			feedback = string(action) + " failed: " + err.Error()
		} else {
			feedback = string(action) + " completed successfully"
			lastCompleted = &step
		}
	}
	c.say(ctx, player, "I reached the four-decision limit.")
	return nil
}

func candidates(request string, scripts []savedScript) []savedScript {
	relevant := slices.Clone(scripts)
	words := strings.Fields(request)
	score := func(script savedScript) int {
		intent := normalize(script.Intent + " " + script.Plan.Name)
		score := 0
		for _, word := range words {
			if len(word) > 2 && strings.Contains(intent, word) {
				score++
			}
		}
		return score
	}
	slices.SortStableFunc(relevant, func(a, b savedScript) int { return score(b) - score(a) })
	return relevant[:min(6, len(relevant))]
}
