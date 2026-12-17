package gen

import (
	"fmt"
	"strings"
)

const handoffHeading = "## Protocol handoff"

// block is one generated block of a guard README.
type block struct {
	part string
	text string
}

// guardInfo is what the index needs from one guard README.
type guardInfo struct {
	name, kind, status, summary string
	handoff
}

// parseReadme reads the Kind, Status and Summary lines and the
// Protocol handoff of a guard README.
func parseReadme(name, text string) (guardInfo, error) {
	lines := splitLines(text)
	info := guardInfo{name: name}
	header := map[string]*string{"Kind: ": &info.kind, "Status: ": &info.status, "Summary: ": &info.summary}
	seen := map[string]bool{}
	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			break
		}
		for prefix, dst := range header {
			if rest, ok := strings.CutPrefix(line, prefix); ok && !seen[prefix] {
				*dst, seen[prefix] = strings.TrimSpace(rest), true
			}
		}
	}
	for prefix := range header {
		if !seen[prefix] {
			return guardInfo{}, fmt.Errorf("guard %s: README.md has no %q line before its first ## heading", name, strings.TrimSpace(prefix))
		}
	}
	start, end, ok := handoffSection(lines)
	if !ok {
		return guardInfo{}, fmt.Errorf("guard %s: README.md has no %q section", name, handoffHeading)
	}
	h, err := parseHandoff(name, start+2, lines[start+1:end])
	if err != nil {
		return guardInfo{}, err
	}
	info.handoff = h
	return info, nil
}

// splitLines splits text into lines without their newlines.
func splitLines(text string) []string {
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// handoffSection returns the line index of the Protocol handoff
// heading and of the line that ends the section (the next ## heading
// or the end of the text).
func handoffSection(lines []string) (start, end int, ok bool) {
	for i, line := range lines {
		if line == handoffHeading {
			start, ok = i, true
			break
		}
	}
	if !ok {
		return 0, 0, false
	}
	end = len(lines)
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") {
			end = i
			break
		}
	}
	return start, end, true
}

var blockParts = []string{"run", "output-bad", "output-good", "code-bad", "code-good"}

// applyBlocks puts the five blocks in the README: each replaces the
// one already there, or, when the README has none, all five go in one
// blank line apart right after the last non-blank line of the Protocol
// handoff. Some but not all present is an error.
func applyBlocks(name, text string, blocks []block) (string, error) {
	result := text
	replaced := 0
	for _, b := range blocks {
		next, found, err := replaceBlock(result, b.part, b.text)
		if err != nil {
			return "", fmt.Errorf("guard %s: README.md: %w", name, err)
		}
		if found {
			replaced++
			result = next
		}
	}
	switch replaced {
	case len(blocks):
		return result, nil
	case 0:
		return insertBlocks(name, text, blocks)
	default:
		return "", fmt.Errorf("guard %s: README.md has %d of the %d generated blocks; it needs all or none", name, replaced, len(blocks))
	}
}

func insertBlocks(name, text string, blocks []block) (string, error) {
	lines := splitLines(text)
	start, end, ok := handoffSection(lines)
	if !ok {
		return "", fmt.Errorf("guard %s: README.md has no %q section", name, handoffHeading)
	}
	last := start
	for i := start + 1; i < end; i++ {
		if strings.TrimSpace(lines[i]) != "" {
			last = i
		}
	}
	texts := make([]string, len(blocks))
	for i, b := range blocks {
		texts[i] = b.text
	}
	result := strings.Join(lines[:last+1], "\n") + "\n\n" + strings.Join(texts, "\n")
	if rest := strings.TrimLeft(strings.Join(lines[last+1:], "\n"), "\n"); rest != "" {
		result += "\n" + rest + "\n"
	}
	return result, nil
}

// readmeBlocks renders the five generated blocks from the normalised
// checks and the tracked files of bad/ and good/.
func readmeBlocks(checks []check, bad, good []codeFile, catalogLinks string) []block {
	return []block{
		{"run", blockText("run", "Run", runBody(checks, catalogLinks))},
		{"output-bad", blockText("output-bad", "Output on bad/", outputBody(checks, "bad"))},
		{"output-good", blockText("output-good", "Output on good/", outputBody(checks, "good"))},
		{"code-bad", blockText("code-bad", "Code: bad/", codeBody(bad))},
		{"code-good", blockText("code-good", "Code: good/", codeBody(good))},
	}
}

// ruleCatalogLinks links each rule id of the guard, in README order, to
// the heading of the catalog list that holds its row.
func ruleCatalogLinks(g guardInfo, rows []catalogRow) (string, error) {
	anchors := map[string]string{}
	for _, r := range rows {
		anchors[r.id] = r.anchor
	}
	links := make([]string, len(g.ids))
	for i, id := range g.ids {
		anchor, ok := anchors[id]
		if !ok {
			return "", fmt.Errorf("guard %s: rule id %q is in no row of catalog.md", g.name, id)
		}
		links[i] = "[" + id + "](../catalog.md#" + anchor + ")"
	}
	return "Catalog rows: " + strings.Join(links, ", ") + "\n\n", nil
}

func runBody(checks []check, catalogLinks string) string {
	var b strings.Builder
	for _, c := range checks {
		b.WriteString("$ " + c.cmd + "\n")
	}
	return catalogLinks + fenced("sh", b.String())
}

func outputBody(checks []check, kind string) string {
	var blocks []string
	for _, c := range checks {
		if c.kind != kind {
			continue
		}
		content := "$ " + c.cmd + "\n"
		if c.out != "" {
			content += c.out + "\n"
		}
		content += fmt.Sprintf("(exit status %d)\n", c.exit)
		blocks = append(blocks, fenced("", content))
	}
	return strings.Join(blocks, "\n")
}
