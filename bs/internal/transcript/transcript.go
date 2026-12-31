// Package transcript reads the session transcripts Claude Code keeps: under
// one folder, <folder>/<session>/subagents/agent-<id>.meta.json and the
// .jsonl beside it. It holds how they are written, and no rule on what they
// say.
package transcript

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Agent is one subagent of a session.
type Agent struct {
	ID, Session, Type, Description string
	// Path is where its transcript is.
	Path string
	// Missing says that there is no transcript at Path.
	Missing bool
	Lines   []Line
}

// Line is one line of a transcript.
type Line struct {
	Type                   string
	Time                   time.Time
	Cwd, Entrypoint, Model string
	// Texts are what the line's message says: its text, or its text blocks.
	Texts []string
}

// Subagents returns the subagents under dir whose type wanted takes, with
// the lines of their transcripts. A line that is not JSON is left out, and so
// is a subagent whose meta file is not. It fails when a file cannot be read.
func Subagents(dir string, wanted func(agentType string) bool) ([]Agent, error) {
	metas, err := fs.Glob(os.DirFS(dir), "*/*/subagents/agent-*.meta.json")
	if err != nil {
		return nil, fmt.Errorf("list the subagents under %s: %w", dir, err)
	}
	var agents []Agent
	for _, meta := range metas {
		agent, told, err := read(dir, meta)
		if err != nil {
			return nil, err
		}
		if told && wanted(agent.Type) {
			agents = append(agents, agent)
		}
	}

	return agents, nil
}

// read reads the subagent whose meta file is at name under dir. told is false
// when that file does not say what the subagent is.
func read(dir, name string) (agent Agent, told bool, err error) {
	file := filepath.Join(dir, filepath.FromSlash(name))
	data, err := os.ReadFile(file)
	if err != nil {
		return Agent{}, false, fmt.Errorf("read what a subagent is: %w", err)
	}
	var meta struct {
		AgentType   string `json:"agentType"`
		Description string `json:"description"`
	}
	if !decode(data, &meta) {
		return Agent{}, false, nil
	}
	agent = Agent{
		ID:          strings.TrimSuffix(strings.TrimPrefix(path.Base(name), "agent-"), ".meta.json"),
		Session:     path.Base(path.Dir(path.Dir(name))),
		Type:        meta.AgentType,
		Description: meta.Description,
		Path:        strings.TrimSuffix(file, ".meta.json") + ".jsonl",
	}
	agent.Lines, err = lines(agent.Path)
	if errors.Is(err, fs.ErrNotExist) {
		agent.Missing, err = true, nil
	}

	return agent, true, err
}

// lines reads the transcript at file.
func lines(file string) ([]Line, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read a transcript: %w", err)
	}
	var read []Line
	for raw := range bytes.Lines(data) {
		var wire struct {
			Type       string    `json:"type"`
			Timestamp  time.Time `json:"timestamp"`
			Cwd        string    `json:"cwd"`
			Entrypoint string    `json:"entrypoint"`
			Message    struct {
				Model   string         `json:"model"`
				Content jsontext.Value `json:"content"`
			} `json:"message"`
		}
		if !decode(raw, &wire) {
			continue
		}
		read = append(read, Line{
			Type: wire.Type, Time: wire.Timestamp, Cwd: wire.Cwd, Entrypoint: wire.Entrypoint,
			Model: wire.Message.Model, Texts: texts(wire.Message.Content),
		})
	}

	return read, nil
}

// texts returns what content says, which is a string or a list of blocks.
func texts(content jsontext.Value) []string {
	var text string
	if content.Kind() == '"' && decode(content, &text) {
		return []string{text}
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if content.Kind() != '[' || !decode(content, &blocks) {
		return nil
	}
	var said []string
	for _, block := range blocks {
		if block.Type == "text" {
			said = append(said, block.Text)
		}
	}

	return said
}

// decode reads the JSON in data into v, and says whether it could. It takes
// what Claude Code may write and json/v2 refuses.
func decode(data []byte, v any) bool {
	return json.Unmarshal(data, v,
		jsontext.AllowInvalidUTF8(true), jsontext.AllowDuplicateNames(true)) == nil
}
