// Package spend is what the tokens of past sessions cost at list prices: the
// table of prices, and the sums over what the transcripts say was used.
package spend

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// Prices are the list prices of models, in USD per million tokens, as they
// were on a date.
type Prices struct {
	Date   string           `json:"date"`
	Models map[string]price `json:"usd_per_million"`
}

type price struct {
	Input     float64 `json:"input"`
	Write5m   float64 `json:"write_5m"`
	Write1h   float64 `json:"write_1h"`
	CacheRead float64 `json:"cache_read"`
	Output    float64 `json:"output"`
	// LongPrompt is nil for a model whose prices do not depend on the length
	// of the prompt.
	LongPrompt *longPrompt `json:"long_prompt"`
}

// longPrompt is what a message costs whose prompt is longer than OverTokens:
// Times each price.
type longPrompt struct {
	OverTokens int     `json:"over_tokens"`
	Times      float64 `json:"times"`
}

// ReadPrices reads a table of prices.
func ReadPrices(data []byte) (Prices, error) {
	var prices Prices
	if err := json.Unmarshal(data, &prices); err != nil {
		return Prices{}, fmt.Errorf("read the prices: %w", err)
	}

	return prices, nil
}

// of is what used costs at the price.
func (p price) of(used transcript.Usage) float64 {
	sum := float64(used.Input)*p.Input + float64(used.CacheWrite5m)*p.Write5m +
		float64(used.CacheWrite1h)*p.Write1h + float64(used.CacheRead)*p.CacheRead +
		float64(used.Output)*p.Output
	prompt := used.Input + used.CacheWrite5m + used.CacheWrite1h + used.CacheRead
	if p.LongPrompt != nil && prompt > p.LongPrompt.OverTokens {
		sum *= p.LongPrompt.Times
	}

	return sum / 1_000_000
}

// Model is what was spent on one model.
type Model struct {
	Name string  `json:"name"`
	USD  float64 `json:"usd"`
	// Tokens are all it used, of every kind.
	Tokens int `json:"tokens"`
	// Unpriced says that there is no price for it: it is in no sum of money.
	Unpriced bool `json:"unpriced"`
}

// Agent is what was spent by the subagents of one type.
type Agent struct {
	Type string  `json:"type"`
	USD  float64 `json:"usd"`
}

// Summary is what was spent.
type Summary struct {
	PricesDate string  `json:"prices_date"`
	USD        float64 `json:"usd"`
	// Main is that of the sessions themselves, and Subagents the rest.
	Main      float64 `json:"main_usd"`
	Subagents float64 `json:"subagent_usd"`
	Models    []Model `json:"by_model"`
	Agents    []Agent `json:"by_agent_type"`
	ScoutRuns int     `json:"scout_runs"`
	ScoutUSD  float64 `json:"scout_usd"`
}

const (
	scout = "bjornstack:scout"
	// synthetic is the model of a message no model wrote.
	synthetic = "<synthetic>"
)

// Summarize returns what was spent in files at prices: in those of a project
// in projects, which holds project folders, and of no headless session. A
// message that several lines or files hold counts once, for the first of files
// that holds it.
func Summarize(files []transcript.File, projects []string, prices Prices) Summary {
	got := Summary{PricesDate: prices.Date}
	models := map[string]*Model{}
	agents := map[string]float64{}
	for _, message := range messages(got.counted(files, projects)) {
		model, ok := models[message.Model]
		if !ok {
			model = &Model{Name: message.Model}
			models[message.Model] = model
		}
		used := message.Usage
		model.Tokens += used.Input + used.Output + used.CacheRead + used.CacheWrite5m + used.CacheWrite1h
		price, priced := prices.Models[message.Model]
		if !priced {
			model.Unpriced = true
			continue
		}
		usd := price.of(used)
		model.USD += usd
		got.USD += usd
		if !message.file.Subagent {
			got.Main += usd
			continue
		}
		got.Subagents += usd
		agents[cmp.Or(message.file.Type, "unknown")] += usd
	}
	for _, name := range slices.Sorted(maps.Keys(models)) {
		got.Models = append(got.Models, *models[name])
	}
	for _, agentType := range slices.Sorted(maps.Keys(agents)) {
		got.Agents = append(got.Agents, Agent{Type: agentType, USD: agents[agentType]})
	}
	got.ScoutUSD = agents[scout]

	return got
}

// counted returns the files that count and counts the scout runs among them.
func (s *Summary) counted(files []transcript.File, projects []string) []transcript.File {
	headless := map[string]bool{}
	for _, file := range files {
		for _, message := range file.Messages {
			if message.Entrypoint != "" && message.Entrypoint != "cli" {
				headless[file.Session] = true
			}
		}
	}
	var counted []transcript.File
	for _, file := range files {
		if len(file.Messages) == 0 || headless[file.Session] ||
			!slices.Contains(projects, review.ProjectOf(file.Messages[0].Cwd)) {
			continue
		}
		if file.Type == scout {
			s.ScoutRuns++
		}
		counted = append(counted, file)
	}

	return counted
}

// message is one message and the file it counts for.
type message struct {
	transcript.Message

	file transcript.File
}

// messages returns each message of files once, with the usage of its line with
// the most output.
func messages(files []transcript.File) []message {
	var all []message
	found := map[string]int{}
	for _, file := range files {
		for _, m := range file.Messages {
			if m.Model == synthetic {
				continue
			}
			i, ok := found[m.ID]
			switch {
			case !ok:
				if m.ID != "" {
					found[m.ID] = len(all)
				}
				all = append(all, message{m, file})
			case m.Usage.Output > all[i].Usage.Output:
				all[i].Usage = m.Usage
			}
		}
	}

	return all
}
