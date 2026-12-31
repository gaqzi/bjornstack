// Package spend is what the tokens of past sessions cost at list prices: the
// table of prices, and the sums over what the transcripts say was used.
package spend

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"time"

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

	return sum * p.times(used) / 1_000_000
}

// times is how many times each price a message that used used costs.
func (p price) times(used transcript.Usage) float64 {
	prompt := used.Input + used.CacheWrite5m + used.CacheWrite1h + used.CacheRead
	if p.LongPrompt != nil && prompt > p.LongPrompt.OverTokens {
		return p.LongPrompt.Times
	}

	return 1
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
	// ScoutLanded is when the first scout run started, zero when none did.
	ScoutLanded time.Time `json:"scout_landed,omitzero"`
	Before      Span      `json:"before_scout"`
	After       Span      `json:"after_scout"`
	// NamedProjects are the folders of the named projects that are counted.
	NamedProjects []string `json:"-"`
	// Runs is what each subagent used, by its id.
	Runs map[string]float64 `json:"-"`
}

const (
	scout = "bjornstack:scout"
	// synthetic is the model of a message no model wrote.
	synthetic = "<synthetic>"
)

// Option sets what Summarize is to take from the last report.
type Option interface {
	apply(*options)
}

type options struct {
	since, until, scoutLanded time.Time
}

// counts says whether what was written at when counts: only what is after
// since and no later than until does, either of which may be zero for no limit.
func (o options) counts(when time.Time) bool {
	return (o.since.IsZero() || when.After(o.since)) && (o.until.IsZero() || !when.After(o.until))
}

type optionFunc func(*options)

func (f optionFunc) apply(o *options) { f(o) }

// Since counts only what was used after when, and landed issues from then on.
func Since(when time.Time) Option {
	return optionFunc(func(o *options) { o.since = when })
}

// Until counts only what was used up to when.
func Until(when time.Time) Option {
	return optionFunc(func(o *options) { o.until = when })
}

// ScoutLandedAt is when the scout landed, as the last report has it. With the
// zero time it is when the first scout run among the files started.
func ScoutLandedAt(when time.Time) Option {
	return optionFunc(func(o *options) { o.scoutLanded = when })
}

// Summarize returns what was spent in files at prices: in those of a project
// in projects, which holds project folders, and of no headless session. Those
// of them in named are the named projects. A message that several lines or
// files hold counts once, for the first of files that holds it. The landed
// issues are left for Count.
func Summarize(files []transcript.File, projects, named []string, prices Prices, opts ...Option) Summary {
	var given options
	for _, opt := range opts {
		opt.apply(&given)
	}
	got := Summary{PricesDate: prices.Date, Runs: map[string]float64{}, ScoutLanded: given.scoutLanded}
	models := map[string]*Model{}
	agents := map[string]float64{}
	counted := got.counted(files, projects, given)
	oldest := given.since
	for _, file := range counted {
		for _, m := range file.Messages {
			if given.scoutLanded.IsZero() && file.Type == scout && (given.until.IsZero() || !m.Time.After(given.until)) &&
				(got.ScoutLanded.IsZero() || m.Time.Before(got.ScoutLanded)) {
				got.ScoutLanded = m.Time
			}
		}
		project := projectOf(file)
		if !slices.Contains(named, project) {
			continue
		}
		if !slices.Contains(got.NamedProjects, project) {
			got.NamedProjects = append(got.NamedProjects, project)
		}
		for _, m := range file.Messages {
			if given.counts(m.Time) && (oldest.IsZero() || m.Time.Before(oldest)) {
				oldest = m.Time
			}
		}
	}
	got.spans(oldest)
	got.carried(counted, prices, given)
	agentName := agentNames(counted, named)
	for _, message := range messages(counted) {
		if !given.counts(message.Time) {
			continue
		}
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
		if slices.Contains(named, projectOf(message.file)) {
			got.span(message.Time).USD += usd
		}
		if !message.file.Subagent {
			got.Main += usd
			continue
		}
		got.Subagents += usd
		got.Runs[message.file.ID] += usd
		agents[agentName(message.file.Type)] += usd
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

// CarryBefore adds to the figures from before the scout landed those of the
// last report, whose transcripts may be gone. What it did not know of before
// stays not known, without the project's name, which may not be named now.
func (s *Summary) CarryBefore(last Summary) {
	before := &s.Before
	if !last.Before.Since.IsZero() {
		before.Since = last.Before.Since
	}
	before.USD += last.Before.USD
	before.Landed += last.Before.Landed
	before.CarriedUSD += last.Before.CarriedUSD
	before.Sessions += last.Before.Sessions
	before.NotKnown = cmp.Or(before.NotKnown, last.Before.NotKnown)
}

// counted returns the files that count and counts the scout runs among them
// that used something that counts.
func (s *Summary) counted(files []transcript.File, projects []string, given options) []transcript.File {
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
		if len(file.Messages) == 0 || headless[file.Session] || !slices.Contains(projects, projectOf(file)) {
			continue
		}
		fresh := slices.ContainsFunc(file.Messages, func(m transcript.Message) bool { return given.counts(m.Time) })
		if file.Type == scout && fresh {
			s.ScoutRuns++
		}
		counted = append(counted, file)
	}

	return counted
}

// projectOf is the folder of the project of a file with a message.
func projectOf(file transcript.File) string {
	return review.ProjectOf(file.Messages[0].Cwd)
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
