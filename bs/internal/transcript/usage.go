package transcript

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Usage is the tokens one message used.
type Usage struct {
	Input, Output, CacheRead, CacheWrite5m, CacheWrite1h int
}

// Message is one line of an assistant message that says what it used. A
// message is written as several lines, each with its id.
type Message struct {
	ID, Model, Cwd, Entrypoint string
	Usage                      Usage
}

// File is what one transcript says was used, by a session or by a subagent of
// one.
type File struct {
	Session  string
	Subagent bool
	// Type is a subagent's agent type, empty when no meta file says it.
	Type     string
	Messages []Message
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
		// Most of a transcript's bytes are lines that say nothing of usage,
		// and are not worth decoding.
		if !bytes.Contains(raw, []byte(`"usage"`)) {
			continue
		}
		if message, ok := message(raw); ok {
			file.Messages = append(file.Messages, message)
		}
	}

	return file, nil
}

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

// message reads the line in raw. ok is false when it is not that of a message
// that says what it used.
func message(raw []byte) (read Message, ok bool) {
	var wire struct {
		Cwd        string `json:"cwd"`
		Entrypoint string `json:"entrypoint"`
		Message    struct {
			ID    string `json:"id"`
			Model string `json:"model"`
			Usage *struct {
				Input         int `json:"input_tokens"`
				Output        int `json:"output_tokens"`
				CacheRead     int `json:"cache_read_input_tokens"`
				CacheWrite    int `json:"cache_creation_input_tokens"`
				CacheCreation struct {
					Hour int `json:"ephemeral_1h_input_tokens"`
				} `json:"cache_creation"`
			} `json:"usage"`
		} `json:"message"`
	}
	if !decode(raw, &wire) || wire.Message.Usage == nil {
		return Message{}, false
	}
	usage := wire.Message.Usage

	return Message{
		ID: wire.Message.ID, Model: wire.Message.Model, Cwd: wire.Cwd, Entrypoint: wire.Entrypoint,
		Usage: Usage{
			Input: usage.Input, Output: usage.Output, CacheRead: usage.CacheRead,
			CacheWrite5m: usage.CacheWrite - usage.CacheCreation.Hour, CacheWrite1h: usage.CacheCreation.Hour,
		},
	}, true
}
