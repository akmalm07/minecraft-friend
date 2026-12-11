package friend

import (
	"context"
	"errors"
	"fmt"
	"log"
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
	Memory  string
}

type cognition struct {
	Controller
	mind            mind
	view            Observation
	seq             int64
	triggers        []string
	inflight        []string
	plan            []Action
	nextStep        int
	actionID        string
	actionAt        time.Time
	result          chan inference
	cancel          context.CancelFunc
	discard         bool
	due             time.Time
	afterPlan       time.Duration
	outage          time.Duration
	lastThreat      string
	lastContact     string
	repeatKind      string
	repeats         int
	previousFailure string
	failedRepeats   int
	lastPvP         time.Time
	chatAt          time.Time
	manual          bool
}

type inference struct {
	decision Decision
	err      error
}

func (c Controller) Serve(ctx context.Context, chats <-chan Chat) {
	m, err := loadMind(c.Memory)
	if err != nil {
		log.Printf("could not load memory, automation paused to preserve the file: %v", err)
		return
	}
	state := cognition{Controller: c, mind: m, due: time.Now(), result: make(chan inference, 1)}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	defer func() {
		if state.cancel != nil {
			state.cancel()
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3500*time.Millisecond)
		defer cancel()
		if state.actionID != "" {
			_ = c.World.Cancel(cleanup)
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			state.tick(ctx, now)
		case chat, ok := <-chats:
			if !ok {
				chats = nil
				continue
			}
			state.chat(ctx, chat)
		case result := <-state.result:
			state.cancel()
			state.cancel = nil
			if state.discard {
				state.inflight = nil
			} else {
				state.decided(result)
			}
		}
	}
}

func (c *cognition) save() {
	if err := c.mind.save(c.Memory); err != nil {
		log.Printf("memory write failed: %v", err)
	}
}

func (c *cognition) trigger(reason string) {
	if slices.Contains(c.triggers, reason) {
		return
	}
	c.triggers = append(c.triggers, reason)
	if len(c.triggers) > 10 {
		c.triggers = c.triggers[1:]
	}
}

func (c *cognition) interrupt(ctx context.Context) {
	if c.cancel != nil {
		c.discard = true
		c.cancel()
	}
	if c.actionID != "" || c.view.Busy {
		if err := c.World.Cancel(ctx); err != nil {
			log.Printf("action cancellation: %v", err)
		}
	}
	c.plan, c.actionID, c.manual = nil, "", false
	c.nextStep = 0
}

func (c *cognition) tick(ctx context.Context, now time.Time) {
	view, err := c.World.Sense(ctx)
	if err != nil {
		return
	}
	if c.view.Epoch != view.Epoch {
		if c.view.Epoch != "" {
			c.interrupt(ctx)
			c.trigger("server restarted")
		} else if view.Busy {
			// An action survived a controller restart. Wait for it or cancel it when paused.
			if c.mind.Paused {
				_ = c.World.Cancel(ctx)
			}
		}
		c.seq, c.lastThreat = 0, ""
	}
	c.view = view
	urgent := false
	for _, event := range view.Events {
		if event.Seq <= c.seq {
			continue
		}
		c.seq = event.Seq
		text := event.Kind + ": " + event.Subject
		if event.Kind == "hurt" && view.Health > 12 {
			continue
		}
		c.trigger(text)
		switch event.Kind {
		case "pvp", "death":
			kind := "episode"
			if event.Kind == "pvp" {
				kind, text = "relationship", event.Subject+" landed a hit on me in PvP"
			}
			c.mind.remember(Note{kind, event.Subject, text, 4})
			c.save()
			if event.Kind == "death" || now.Sub(c.lastPvP) >= 5*time.Second {
				urgent = true
				c.lastPvP = now
			}
		case "hurt":
			urgent = view.Health <= 7 || urgent
		case "joined", "respawn", "dimension", "spawn":
			if c.outage == 0 {
				c.due, c.afterPlan = now, 0
			}
			c.mind.remember(Note{"episode", event.Subject, text, 2})
			c.save()
		}
	}
	if urgent {
		c.interrupt(ctx)
		c.due = now
	}
	if !view.Ready || view.Busy || c.mind.Paused && !c.manual {
		return
	}
	threat, contact := "", ""
	for _, entity := range view.Entities {
		parts := strings.Fields(entity)
		if len(parts) < 2 {
			continue
		}
		if threat == "" && strings.HasSuffix(parts[1], ":hostile_to_you") {
			threat = parts[0]
		}
		if contact == "" {
			contact, _ = strings.CutPrefix(parts[1], "player:")
		}
	}
	if threat != "" && c.lastThreat != threat {
		c.trigger("a visible hostile is targeting you")
	}
	if contact != "" && c.lastContact != contact {
		c.trigger("nearby player: " + contact)
		if c.outage == 0 {
			c.due, c.afterPlan = now, 0
		}
	}
	c.lastThreat, c.lastContact = threat, contact
	if c.actionID != "" {
		if view.ActionID != c.actionID {
			if now.Sub(c.actionAt) < 3*time.Second {
				return
			}
			c.finishAction("action delivery failed")
		} else {
			c.finishAction(view.Outcome)
		}
	}
	if c.nextStep < len(c.plan) {
		action := c.plan[c.nextStep]
		if action.Kind == "say" && !c.manual && (view.Listeners == 0 || c.recentlySaid(action.Target)) {
			c.finishAction("ok:skipped repeated or unattended chat")
			return
		}
		c.actionID = strconv.FormatInt(time.Now().UnixNano(), 10)
		c.actionAt = now
		if err := c.World.Act(ctx, view.Epoch, c.actionID, action); err != nil {
			log.Printf("action submission kind=%s error=%v", action.Kind, err)
			// The next snapshot resolves whether Minecraft accepted the request.
		}
		return
	}
	if c.cancel == nil && c.Models.available() && !now.Before(c.due) &&
		(c.chatAt.IsZero() || now.Sub(c.chatAt) >= 800*time.Millisecond) {
		c.think(ctx)
	}
}

func (c *cognition) finishAction(outcome string) {
	action := c.plan[c.nextStep]
	success := strings.HasPrefix(outcome, "ok:")
	if success && action.Kind == c.repeatKind {
		c.repeats++
	} else {
		c.repeatKind, c.repeats = action.Kind, 1
	}
	log.Printf("action kind=%s success=%t outcome=%q", action.Kind, success, outcome)
	if !success {
		if action.Kind == c.previousFailure {
			c.failedRepeats++
		} else {
			c.previousFailure, c.failedRepeats = action.Kind, 1
		}
		if c.failedRepeats > 1 && c.outage == 0 {
			c.due = time.Now().Add(min(15*time.Second, time.Duration(c.failedRepeats-1)*3*time.Second))
		}
		text := action.Kind + " " + action.Target + " failed: " + outcome
		c.trigger(clipText(text, 240))
		c.mind.remember(Note{"strategy", action.Kind, clipText(text, 230), 2})
		c.plan = nil
	} else {
		c.nextStep++
		c.previousFailure, c.failedRepeats = "", 0
		if action.Kind == "say" && outcome == "ok:spoke" {
			c.mind.hear("MinecraftFriend", action.Target)
		}
		if c.nextStep == len(c.plan) {
			if !c.manual {
				c.mind.practice(c.mind.Intentions.Goal, c.plan)
			}
			c.trigger("completed: " + outcome)
			if c.repeats >= 4 {
				c.trigger(fmt.Sprintf("%d successive %s actions. Review whether this advances your current milestone.", c.repeats, c.repeatKind))
			}
			c.plan = nil
			if c.afterPlan > 0 {
				c.due = time.Now().Add(c.afterPlan)
			}
		}
	}
	if len(c.plan) == 0 {
		c.nextStep, c.manual, c.afterPlan = 0, false, 0
	}
	c.actionID = ""
	c.save()
}

func (c *cognition) recentlySaid(message string) bool {
	for i := len(c.mind.Chat) - 1; i >= 0; i-- {
		chat := c.mind.Chat[i]
		if time.Since(chat.At) > 2*time.Minute {
			break
		}
		if chat.Speaker == "MinecraftFriend" && normalize(chat.Text) == normalize(message) {
			return true
		}
	}
	return false
}

func clipText(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	for maxBytes > 0 && s[maxBytes]&0xc0 == 0x80 {
		maxBytes--
	}
	return s[:maxBytes]
}

func (c *cognition) think(ctx context.Context) {
	chats := c.mind.Chat[max(0, len(c.mind.Chat)-8):]
	query := append(slices.Clone(c.triggers), c.mind.Intentions.Goal, c.mind.Intentions.LongGoal, c.view.Position,
		strings.Join(c.view.Entities, " "))
	for _, chat := range chats[max(0, len(chats)-3):] {
		query = append(query, chat.Speaker, chat.Text)
	}
	input := thinkingInput{
		World: c.view, Personality: c.mind.Personality, Intentions: c.mind.Intentions, Triggers: c.triggers,
		Chat: chats, Recall: c.mind.recall(strings.Join(query, " ")), Skills: c.mind.skills(strings.Join(query, " ")),
	}
	for _, reason := range c.triggers {
		if strings.HasPrefix(reason, "chat from ") && len(chats) > 0 {
			input.NewChat = chats[len(chats)-1].Speaker + ": " + chats[len(chats)-1].Text
			break
		}
	}
	payload, err := input.compact(c.Models.Budget.ContextBytes)
	if err != nil {
		c.decided(inference{err: err})
		return
	}
	task, cancel := context.WithTimeout(ctx, 45*time.Second)
	c.cancel, c.discard = cancel, false
	go func() {
		decision, err := c.Models.decide(task, payload)
		c.result <- inference{decision, err}
	}()
	c.inflight, c.triggers = c.triggers, nil
}

func (c *cognition) decided(result inference) {
	defer func() { c.inflight = nil }()
	if result.err != nil {
		for _, reason := range c.inflight {
			c.trigger(reason)
		}
		c.outage = min(2*time.Minute, max(8*time.Second, 2*c.outage))
		if errors.Is(result.err, errBudget) {
			c.outage = 2 * time.Minute
		}
		c.due = time.Now().Add(c.outage)
		c.trigger(clipText("last decision could not run: "+result.err.Error(), 200))
		log.Printf("decision deferred retry=%s error=%v", c.outage, result.err)
		return
	}
	c.outage = 0
	d := result.decision
	actions := d.Actions
	if d.Skill != "" {
		var err error
		actions, err = c.mind.bind(d.Skill, d.Bindings)
		if err != nil {
			c.trigger("skill error: " + err.Error())
		}
	}
	changed := c.mind.Intentions.Goal != d.Goal
	c.mind.Intentions = Intentions{d.Goal, d.LongGoal, d.Reason}
	if d.Mood != "" {
		c.mind.Personality.Mood = d.Mood
	}
	if d.Preference != "" {
		c.mind.Personality.Interest = d.Preference
	}
	c.mind.remember(d.Memory)
	c.save()
	kinds := make([]string, 0, len(actions))
	for _, action := range actions {
		kinds = append(kinds, action.Kind)
	}
	log.Printf("decision goal_changed=%t actions=%v skill=%q mood=%q", changed, kinds, d.Skill, d.Mood)
	c.plan, c.nextStep = actions, 0
	c.due = time.Now()
	delay := time.Duration(d.Reconsider) * time.Second
	if len(actions) == 0 {
		c.due = c.due.Add(max(10*time.Second, delay))
	} else {
		c.afterPlan = delay
	}
}

func (c *cognition) chat(ctx context.Context, chat Chat) {
	request := normalize(chat.Request)
	owner := c.Owner == "" || strings.EqualFold(c.Owner, chat.Player)
	control, prefixed := strings.CutPrefix(request, "friend ")
	if owner && prefixed {
		switch control {
		case "help":
			c.say(ctx, chat.Player, "Controls: friend status, friend pause, friend resume, friend scripts, friend run NAME.")
			return
		case "status":
			mode := "playing"
			if c.mind.Paused {
				mode = "paused"
			}
			if !c.view.Ready {
				mode = "unavailable"
			}
			c.say(ctx, chat.Player, fmt.Sprintf("%s · %s · %s", mode, c.Models.Provider(), c.mind.Intentions.Goal))
			return
		case "pause":
			c.mind.Paused = true
			c.interrupt(ctx)
			c.save()
			c.say(ctx, chat.Player, "Autonomy paused.")
			return
		case "resume":
			c.mind.Paused = false
			c.save()
			c.trigger("resumed")
			c.due = time.Now()
			c.say(ctx, chat.Player, "Autonomy resumed.")
			return
		case "scripts":
			scripts, err := c.Library.list(chat.Player)
			if err != nil {
				c.say(ctx, chat.Player, "Could not read saved scripts.")
				return
			}
			names := make([]string, 0, len(scripts))
			for _, script := range scripts {
				names = append(names, script.Plan.Name)
			}
			if len(names) == 0 {
				c.say(ctx, chat.Player, "No saved scripts.")
			}
			for start := 0; start < len(names); start += 6 {
				c.say(ctx, chat.Player, strings.Join(names[start:min(start+6, len(names))], ", "))
			}
			return
		}
		if name, ok := strings.CutPrefix(control, "run "); ok {
			c.replay(ctx, chat.Player, name)
			return
		}
	}
	c.mind.hear(chat.Player, clipText(chat.Request, 230))
	c.save()
	if c.cancel != nil && !c.discard {
		for _, reason := range c.inflight {
			c.trigger(reason)
		}
		c.discard = true
		c.cancel()
	}
	c.trigger("chat from " + chat.Player)
	c.chatAt = time.Now()
	if c.outage == 0 {
		c.due = time.Now()
		c.afterPlan = 0
	}
}

func (c *cognition) replay(ctx context.Context, player, name string) {
	if !c.view.Ready {
		c.say(ctx, player, "MinecraftFriend is unavailable.")
		return
	}
	scripts, err := c.Library.list(player)
	if err == nil {
		for _, script := range scripts {
			if script.Plan.Name != name {
				continue
			}
			actions, err := script.Plan.actions()
			if err != nil {
				c.say(ctx, player, err.Error())
				return
			}
			c.interrupt(ctx)
			c.plan, c.manual = actions, true
			c.say(ctx, player, "Playing "+name+".")
			return
		}
	}
	c.say(ctx, player, "Saved script unavailable.")
}

func (c *cognition) say(ctx context.Context, player, message string) {
	if err := c.World.Say(ctx, player, message); err != nil && ctx.Err() == nil {
		log.Printf("control response failed: %v", err)
	}
}
