package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/fwwz-id/dnd-game/game"
)

// narrator talks to any service that speaks the OpenAI chat format, such as
// SumoPod, OpenRouter or a model on your own machine.
type narrator struct {
	url, key, model string
	pause           time.Duration // before the first retry
}

type message struct {
	Role      string `json:"role"`
	Content   string `json:"content"`
	Reasoning string `json:"reasoning_content,omitzero"`
	Calls     []call `json:"tool_calls,omitempty"`
	CallID    string `json:"tool_call_id,omitzero"`

	finish string
}

type call struct {
	Index    int    `json:"index,omitzero"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func oops(friendly, format string, a ...any) error {
	return &game.NarratorError{Friendly: friendly, Err: fmt.Errorf(format, a...)}
}

// Some models leave their private thinking or raw tool syntax in the answer.
var private = regexp.MustCompile(`(?s)<think>.*?(</think>|$)|<\|?tool_call.*$`)

func clean(text string) string { return strings.TrimSpace(private.ReplaceAllString(text, "")) }

var outOfCredit = regexp.MustCompile(`(?i)balance|credit|budget|quota`)

// post sends one request, and tries again when the service is busy or unreachable.
func (n *narrator) post(ctx context.Context, body map[string]any) (*http.Response, error) {
	body["model"], body["stream"] = n.model, true
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	for try := 1; ; try++ {
		req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(n.url, "/")+"/chat/completions", bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		if n.key != "" {
			req.Header.Set("Authorization", "Bearer "+n.key)
		}
		res, err := http.DefaultClient.Do(req)
		if err == nil && res.StatusCode == 200 {
			return res, nil
		}
		status, text := 0, []byte{}
		if err == nil {
			status = res.StatusCode
			text, _ = io.ReadAll(io.LimitReader(res.Body, 300))
			res.Body.Close()
			err = fmt.Errorf("%d %s", status, text)
		}
		if try < 3 && ctx.Err() == nil && (status == 0 || status == 429 || status >= 500) {
			time.Sleep(n.pause * time.Duration(try))
			continue
		}
		friendly := fmt.Sprintf("The narrator had a problem (%d). Nothing you did is lost.", status)
		switch {
		case status == 0:
			friendly = "The narrator cannot be reached right now. Try again shortly."
		case status == 401 || status == 403:
			friendly = "The narrator cannot sign in. Check the narrator key on the server."
		case status == 402 || outOfCredit.Match(text):
			friendly = "The narrator’s account may be out of credit. Whoever runs this server can top it up."
		case status == 429:
			friendly = "The narrator is catching their breath. Try again in a minute."
		}
		return nil, &game.NarratorError{Friendly: friendly, Err: err}
	}
}

// ask streams one answer: text and tool calls.
func (n *narrator) ask(ctx context.Context, body map[string]any, onText func(string)) (*message, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	res, err := n.post(ctx, body)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	m, text := &message{Role: "assistant"}, ""
	for in := bufio.NewReader(res.Body); ; {
		line, err := in.ReadString('\n')
		if data, ok := strings.CutPrefix(line, "data:"); ok && strings.HasPrefix(strings.TrimSpace(data), "{") {
			var part struct {
				Error   any `json:"error"`
				Choices []struct {
					Finish string  `json:"finish_reason"`
					Delta  message `json:"delta"`
				} `json:"choices"`
			}
			if err := json.Unmarshal([]byte(data), &part); err != nil {
				return nil, err
			}
			if part.Error != nil {
				return nil, fmt.Errorf("stream: %v", part.Error)
			}
			for _, c := range part.Choices {
				m.finish = cmp.Or(c.Finish, m.finish)
				m.Reasoning += c.Delta.Reasoning
				if c.Delta.Content != "" {
					text += c.Delta.Content
					onText(clean(text))
				}
				for _, d := range c.Delta.Calls {
					if d.Index < 0 || d.Index > 50 {
						return nil, errors.New("odd tool call index")
					}
					for len(m.Calls) <= d.Index {
						m.Calls = append(m.Calls, call{ID: fmt.Sprintf("call_%d", len(m.Calls)), Type: "function"})
					}
					c := &m.Calls[d.Index]
					c.ID = cmp.Or(d.ID, c.ID)
					c.Function.Name = cmp.Or(d.Function.Name, c.Function.Name)
					c.Function.Arguments += d.Function.Arguments
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, oops("The narrator was cut off. Nothing you did is lost.", "stream: %w", err)
		}
	}
	m.Content = clean(text)
	return m, nil
}

func join(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + "\n\n" + b
}

// narrate is a game.Narrate: it lets the AI use tools until the story is told.
func (n *narrator) narrate(ctx context.Context, system, prompt string, tools []game.Tool, onText func(string)) (string, error) {
	messages := []message{{Role: "system", Content: system}, {Role: "user", Content: prompt}}
	byName, spec := map[string]game.Tool{}, []any{}
	for _, t := range tools {
		byName[t.Name] = t
		spec = append(spec, map[string]any{"type": "function", "function": map[string]any{"name": t.Name, "description": t.Description, "parameters": t.Schema}})
	}
	story, empty := "", false
	for range 10 {
		m, err := n.ask(ctx, map[string]any{"messages": messages, "tools": spec, "max_tokens": 8000}, func(t string) { onText(join(story, t)) })
		if err != nil {
			return "", err
		}
		if m.finish == "content_filter" {
			return "", oops("The narrator would rather not go there. Try a different action.", "filtered")
		}
		if len(m.Calls) == 0 {
			if len(m.Content) > 200 {
				// Smaller models often narrate before a tool call and then again after it. A full reply replaces the early draft.
				return m.Content, nil
			}
			if m.Content != "" {
				return join(story, m.Content), nil
			}
			if empty {
				return "", fmt.Errorf("empty reply (%s)", m.finish)
			}
			empty = true
			messages = append(messages, message{Role: "user", Content: "Please narrate now, ending with the OPTIONS line."})
			continue
		}
		story = join(story, m.Content)
		messages = append(messages, *m)
		for _, c := range m.Calls {
			out, err := "", errors.New("Unknown tool.")
			if t, ok := byName[c.Function.Name]; ok {
				out, err = t.Run([]byte(cmp.Or(c.Function.Arguments, "{}")))
			}
			if err != nil {
				out = "Error: " + err.Error()
			}
			messages = append(messages, message{Role: "tool", CallID: c.ID, Content: out})
		}
	}
	if story == "" {
		return "", errors.New("too many steps")
	}
	return story, nil
}

// write makes a new adventure from an idea.
func (n *narrator) write(ctx context.Context, idea, id string, level int) (a *game.Adventure, err error) {
	for range 2 {
		body := map[string]any{"messages": []message{{Role: "user", Content: game.WriterPrompt(idea, level)}}, "response_format": map[string]string{"type": "json_object"}, "max_tokens": 24000}
		// Light thinking is enough for this and takes seconds instead of a minute. Services that don't know the setting get a plain request.
		body["reasoning_effort"] = "low"
		m, err := n.ask(ctx, body, func(string) {})
		if err != nil && strings.HasPrefix(err.Error(), "400") {
			delete(body, "reasoning_effort")
			m, err = n.ask(ctx, body, func(string) {})
		}
		if err != nil {
			return nil, err
		}
		if a, err = game.ReadAdventure(m.Content, id, level); err == nil {
			return a, nil
		}
	}
	return nil, oops("That idea did not turn into a story. Try again or word it differently.", "unreadable adventure")
}
