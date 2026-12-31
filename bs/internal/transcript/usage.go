package transcript

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Usage is the tokens one message used.
type Usage struct {
	Input, Output, CacheRead, CacheWrite5m, CacheWrite1h int
}

// Message is one line of an assistant message that says what it used. A
// message is written as several lines, each with its id.
type Message struct {
	ID, Model, Cwd, Entrypoint string
	Time                       time.Time
	Usage                      Usage
	// Tools are the tools the line calls.
	Tools []ToolUse
}

// ToolUse is one call of a tool.
type ToolUse struct {
	ID, Name string
	// AgentType is the type of the agent a call of Agent starts.
	AgentType string
}

// Result is what answered a call of a tool: its result, or the notification
// of a task it started.
type Result struct {
	ToolUseID string
	// Chars is how many characters it says.
	Chars int
	// After is how many of the transcript's Messages came before it.
	After int
}

// File is what one transcript says was used, by a session or by a subagent of
// one.
type File struct {
	Session  string
	Subagent bool
	// ID is a subagent's id, empty for a session.
	ID string
	// Type is a subagent's agent type, empty when no meta file says it.
	Type     string
	Messages []Message
	Results  []Result
	// Compactions are where the context was compacted, each as how many of
	// Messages came before it.
	Compactions []int
}

// Files returns the transcripts under dir: those of the sessions first, then
// those of their subagents. A line that is not JSON is left out. It fails when
// a transcript cannot be read.
func Files(dir string) ([]File, error) {
	var files []File
	for _, pattern := range []string{"*/*.jsonl", "*/*/subagents/agent-*.jsonl"} {
		names, err := fs.Glob(os.DirFS(dir), pattern)
		if err != nil {
			return nil, fmt.Errorf("list the transcripts under %s: %w", dir, err)
		}
		for _, name := range names {
			file, err := used(dir, name)
			if err != nil {
				return nil, err
			}
			files = append(files, file)
		}
	}

	return files, nil
}

// used reads the transcript at name under dir.
func used(dir, name string) (File, error) {
	full := filepath.Join(dir, filepath.FromSlash(name))
	file := File{Session: strings.TrimSuffix(path.Base(name), ".jsonl")}
	if path.Base(path.Dir(name)) == "subagents" {
		file.Session, file.Subagent = path.Base(path.Dir(path.Dir(name))), true
		file.ID = strings.TrimPrefix(strings.TrimSuffix(path.Base(name), ".jsonl"), "agent-")
		var err error
		if file.Type, err = agentType(strings.TrimSuffix(full, ".jsonl") + ".meta.json"); err != nil {
			return File{}, err
		}
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return File{}, fmt.Errorf("read a transcript: %w", err)
	}
	for raw := range bytes.Lines(data) {
		// Most of a transcript's bytes are lines that say none of this, and
		// are not worth decoding.
		if slices.ContainsFunc(markers, func(marker []byte) bool { return bytes.Contains(raw, marker) }) {
			file.add(raw)
		}
	}

	return file, nil
}

// markers are what the lines Files takes something from hold one of.
var markers = [][]byte{
	[]byte(`"usage"`), []byte(`"tool_result"`), []byte(`<task-notification>`), []byte(`"isCompactSummary":true`),
}

// notified matches the id a task's notification gives the call that started
// it.
var notified = regexp.MustCompile(`^<task-notification>[^\x00]*?<tool-use-id>([^<]+)</tool-use-id>`)

// agentType reads the agent type from the meta file at name, empty when the
// file is not there or does not say.
func agentType(name string) (string, error) {
	data, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read what a subagent is: %w", err)
	}
	var meta struct {
		AgentType string `json:"agentType"`
	}
	decode(data, &meta)

	return meta.AgentType, nil
}

type wireUsage struct {
	Input         int `json:"input_tokens"`
	Output        int `json:"output_tokens"`
	CacheRead     int `json:"cache_read_input_tokens"`
	CacheWrite    int `json:"cache_creation_input_tokens"`
	CacheCreation struct {
		Hour int `json:"ephemeral_1h_input_tokens"`
	} `json:"cache_creation"`
}

type wireBlock struct {
	Type      string         `json:"type"`
	Text      string         `json:"text"`
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Input     jsontext.Value `json:"input"`
	ToolUseID string         `json:"tool_use_id"`
	Content   jsontext.Value `json:"content"`
}

// add takes from the line in raw what it says of the context and its use.
func (f *File) add(raw []byte) {
	var wire struct {
		Type       string    `json:"type"`
		Timestamp  time.Time `json:"timestamp"`
		Cwd        string    `json:"cwd"`
		Entrypoint string    `json:"entrypoint"`
		Compacted  bool      `json:"isCompactSummary"`
		Attachment struct {
			Type   string         `json:"type"`
			Prompt jsontext.Value `json:"prompt"`
		} `json:"attachment"`
		Message struct {
			ID      string         `json:"id"`
			Model   string         `json:"model"`
			Content jsontext.Value `json:"content"`
			Usage   *wireUsage     `json:"usage"`
		} `json:"message"`
	}
	if !decode(raw, &wire) {
		return
	}
	switch usage := wire.Message.Usage; {
	case wire.Compacted:
		f.Compactions = append(f.Compactions, len(f.Messages))
	case usage != nil:
		f.Messages = append(f.Messages, Message{
			ID: wire.Message.ID, Model: wire.Message.Model, Cwd: wire.Cwd, Entrypoint: wire.Entrypoint,
			Time: wire.Timestamp,
			Usage: Usage{
				Input: usage.Input, Output: usage.Output, CacheRead: usage.CacheRead,
				CacheWrite5m: usage.CacheWrite - usage.CacheCreation.Hour, CacheWrite1h: usage.CacheCreation.Hour,
			},
			Tools: tools(wire.Message.Content),
		})
	case wire.Type == "user":
		f.answered(wire.Message.Content)
	case wire.Attachment.Type == "queued_command":
		f.notification(wire.Attachment.Prompt)
	}
}

// blocks are the blocks of content, none when it is not a list of them.
func blocks(content jsontext.Value) []wireBlock {
	var found []wireBlock
	if content.Kind() != '[' || !decode(content, &found) {
		return nil
	}

	return found
}

// tools returns the calls of tools in content.
func tools(content jsontext.Value) []ToolUse {
	var found []ToolUse
	for _, block := range blocks(content) {
		if block.Type != "tool_use" {
			continue
		}
		var input struct {
			AgentType string `json:"subagent_type"`
		}
		// Only a call of Agent names a type: any other input is let be.
		decode(block.Input, &input)
		found = append(found, ToolUse{ID: block.ID, Name: block.Name, AgentType: input.AgentType})
	}

	return found
}

// answered takes the results content holds, or the notification it is.
func (f *File) answered(content jsontext.Value) {
	for _, block := range blocks(content) {
		if block.Type == "tool_result" {
			texts, _ := said(block.Content)
			f.result(block.ToolUseID, strings.Join(texts, ""))
		}
	}
	f.notification(content)
}

// notification takes content when it is the notification of a task.
func (f *File) notification(content jsontext.Value) {
	texts, _ := said(content)
	text := strings.Join(texts, "")
	if found := notified.FindStringSubmatch(text); found != nil {
		f.result(found[1], text)
	}
}

func (f *File) result(toolUseID, text string) {
	f.Results = append(f.Results, Result{
		ToolUseID: toolUseID, Chars: utf8.RuneCountInString(text), After: len(f.Messages),
	})
}
