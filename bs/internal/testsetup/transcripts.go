package testsetup

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Projects is a folder of session transcripts as Claude Code keeps them, one
// folder per project and in it one per session.
type Projects struct {
	t   *testing.T
	dir string
}

// NewProjects makes an empty one, removed after the test.
func NewProjects(t *testing.T) *Projects {
	t.Helper()

	return &Projects{t: t, dir: t.TempDir()}
}

// Dir is the folder.
func (p *Projects) Dir() string {
	return p.dir
}

// Subagent is where the files of one subagent go.
type Subagent struct {
	Folder, Session, ID string
}

// Path is the transcript of the subagent.
func (p *Projects) Path(agent Subagent) string {
	return filepath.Join(p.dir, agent.Folder, agent.Session, "subagents", "agent-"+agent.ID+".jsonl")
}

// SessionPath is the transcript of the session that started the subagent.
func (p *Projects) SessionPath(agent Subagent) string {
	return filepath.Join(p.dir, agent.Folder, agent.Session+".jsonl")
}

// Session writes the lines of the transcript of the session that started the
// subagent.
func (p *Projects) Session(agent Subagent, lines ...string) {
	p.t.Helper()
	p.write(p.SessionPath(agent), strings.Join(lines, "\n")+"\n")
}

// BashCalls is a list of calls of the Bash tool, as the content of a line.
func BashCalls(commands ...string) []map[string]any {
	blocks := make([]map[string]any, 0, len(commands))
	for _, command := range commands {
		blocks = append(blocks, map[string]any{
			"type": "tool_use", "name": "Bash", "input": map[string]any{"command": command},
		})
	}

	return blocks
}

// Meta writes the file that says what the subagent is.
func (p *Projects) Meta(agent Subagent, agentType, description string) {
	p.t.Helper()
	p.write(strings.TrimSuffix(p.Path(agent), ".jsonl")+".meta.json",
		marshal(p.t, map[string]any{"agentType": agentType, "description": description}))
}

// BrokenMeta writes a meta file that was cut off.
func (p *Projects) BrokenMeta(agent Subagent) {
	p.t.Helper()
	p.write(strings.TrimSuffix(p.Path(agent), ".jsonl")+".meta.json", `{"agentType":`)
}

// Unreadable puts a folder where the subagent's transcript is to be, which
// cannot be read as one.
func (p *Projects) Unreadable(agent Subagent) {
	p.t.Helper()
	if err := os.MkdirAll(p.Path(agent), 0o700); err != nil {
		p.t.Fatalf("make the folder %s: %s", p.Path(agent), err)
	}
}

// UnreadableSession puts a folder where the transcript of the subagent's
// session is to be.
func (p *Projects) UnreadableSession(agent Subagent) {
	p.t.Helper()
	if err := os.MkdirAll(p.SessionPath(agent), 0o700); err != nil {
		p.t.Fatalf("make the folder %s: %s", p.SessionPath(agent), err)
	}
}

// Transcript writes the lines of the subagent's transcript.
func (p *Projects) Transcript(agent Subagent, lines ...string) {
	p.t.Helper()
	p.write(p.Path(agent), strings.Join(lines, "\n")+"\n")
}

func (p *Projects) write(path, text string) {
	p.t.Helper()
	WriteFile(p.t, path, text)
}

// WriteFile puts text in the file at path, which the test got from the code
// under test or from a folder of its own, making its folders.
func WriteFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("make the folder of %s: %s", path, err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatalf("write %s: %s", path, err)
	}
}

// Line is one line of a transcript.
type Line struct {
	Type, Timestamp, Cwd, Entrypoint string
	// Model is the model of an assistant line.
	Model string
	// Content is a string, or a list of blocks.
	Content any
	// ID and Usage are the id of an assistant message and what it used.
	ID    string
	Usage map[string]any
}

// JSON is the line as the transcript holds it.
func (l Line) JSON(t *testing.T) string {
	t.Helper()
	message := map[string]any{"role": l.Type, "content": l.Content}
	if l.Model != "" {
		message["model"] = l.Model
	}
	if l.Usage != nil {
		message["id"], message["usage"] = l.ID, l.Usage
	}

	return marshal(t, map[string]any{
		"type": l.Type, "timestamp": l.Timestamp, "cwd": l.Cwd, "entrypoint": l.Entrypoint, "message": message,
	})
}

// TextBlocks is a list of text blocks, as the content of a line.
func TextBlocks(texts ...string) []map[string]any {
	blocks := make([]map[string]any, 0, len(texts))
	for _, text := range texts {
		blocks = append(blocks, map[string]any{"type": "text", "text": text})
	}

	return blocks
}

func marshal(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %v: %s", v, err)
	}

	return string(data)
}
