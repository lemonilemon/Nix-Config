package collect

import (
	"encoding/json"
	"os"
	"sync"
)

// The Claude card's second source: the rate limits claude-hud copies out of Claude
// Code's statusline input into display.externalUsageWritePath. Used only when
// EWW_BAR_CLAUDE_USAGE_SNAPSHOT names that file.

const (
	// claudeReadingFresh is seconds: a reading this young is shown without asking
	// the API.
	claudeReadingFresh = 5 * 60

	// claudeReadingLive is seconds: one quota probe period (AiRefreshCycle(6) at
	// 300 s in app.go) plus claudeReadingFresh. Older readings are shown "as of".
	claudeReadingLive = 6*300 + claudeReadingFresh
)

// claudeReading is one usage report in the usage API's shape, and when it was taken.
type claudeReading struct {
	Body string
	Plan any
	At   float64
}

var (
	claudeReadingLock    sync.Mutex
	lastClaudeAPIReading *claudeReading
)

func claudeUsageSnapshotPath() string {
	return Strip(os.Getenv("EWW_BAR_CLAUDE_USAGE_SNAPSHOT"))
}

// ClaudeSnapshotReading reads claude-hud's snapshot, renaming its used_percentage to
// the API's utilization so ClaudeQuotaStateFromJSON can build the card.
func ClaudeSnapshotReading(path string, nowEpoch float64) (claudeReading, bool) {
	text, ok := ReadTextFile(path)
	if !ok {
		return claudeReading{}, false
	}
	var snapshot map[string]any
	if !ParseJSON(text, &snapshot) {
		return claudeReading{}, false
	}
	at, parsed := ParseISOEpoch(snapshot["updated_at"])
	if !parsed || at <= 0 {
		return claudeReading{}, false
	}

	body := map[string]any{}
	for _, key := range []string{"five_hour", "seven_day"} {
		window, isMap := snapshot[key].(map[string]any)
		if !isMap || window["used_percentage"] == nil {
			continue
		}
		body[key] = map[string]any{
			"utilization": window["used_percentage"],
			"resets_at":   window["resets_at"],
		}
	}
	if len(body) == 0 {
		return claudeReading{}, false
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return claudeReading{}, false
	}

	var plan any = "--"
	if oauth, ok := ClaudeLoadOAuth(); ok {
		plan = claudePlan(oauth)
	}
	return claudeReading{Body: string(encoded), Plan: plan, At: min(at, nowOr(nowEpoch))}, true
}

// Card renders the reading at nowEpoch. A window whose reset has passed reads 0% with
// no countdown, and a reading older than claudeReadingLive says when it was taken.
func (reading claudeReading) Card(nowEpoch float64) Quota {
	now := nowOr(nowEpoch)
	card := ClaudeQuotaStateFromJSON(reading.Body, reading.Plan, now)
	if card.Status != "live" {
		return card
	}

	passed := claudeResetsPassed(reading.Body, now)
	for i, window := range card.Windows {
		if passed[window.Label] {
			card.Windows[i] = QuotaWindow{
				Label: window.Label, Percent: 0, Value: "0%",
				Remaining: "--", Reset: "--", Class: QuotaWindowClass(0, true),
			}
		}
	}
	card.Class = QuotaCardClass(card)
	card.Updated = clockHHMM(reading.At)
	if now-reading.At > claudeReadingLive {
		card.Status = "as of " + restoredClock(reading.At, now)
	}
	return card
}

// claudeResetsPassed names the windows, by card label, whose reset time is at or
// before now. It finds each window the way ClaudeQuotaStateFromJSON does.
func claudeResetsPassed(body string, now float64) map[string]bool {
	passed := map[string]bool{}
	var fields map[string]any
	if !ParseJSON(body, &fields) {
		return passed
	}
	for _, window := range claudeWindowFields(fields) {
		reset, parsed := ParseISOEpoch(pyOr(window.Fields["resets_at"], window.Fields["reset_at"]))
		if !parsed {
			reset = NumberValue(window.Fields, "resets_at", "reset_at")
		}
		if reset > 0 && reset <= now {
			passed[window.Label] = true
		}
	}
	return passed
}

// over lays the snapshot's windows over base, an API reading, keeping what only the
// API reports: the per-model limits and the reset credits.
func (snapshot claudeReading) over(base claudeReading) claudeReading {
	var merged, top map[string]any
	if !ParseJSON(base.Body, &merged) || !ParseJSON(snapshot.Body, &top) {
		return snapshot
	}
	for key, value := range top {
		merged[key] = value
	}
	encoded, err := json.Marshal(merged)
	if err != nil {
		return snapshot
	}
	return claudeReading{Body: string(encoded), Plan: snapshot.Plan, At: snapshot.At}
}

// ClaudeCard builds the Claude card from the newest reading: the snapshot at path laid
// over the last API answer while that answer is under claudeReadingLive old, or the
// API answer alone. With allowAPI it asks the API when its last answer is older than
// claudeReadingFresh. With no reading at all it returns the API's failure card, or
// previous when the API was not asked.
func ClaudeCard(path string, allowAPI bool, previous Quota) Quota {
	now := nowOr(0)

	claudeReadingLock.Lock()
	api := lastClaudeAPIReading
	claudeReadingLock.Unlock()

	asked := allowAPI && (api == nil || now-api.At > claudeReadingFresh)
	var failure Quota
	if asked {
		body, plan, failed, ok := claudeFetchUsage()
		failure = failed
		if ok {
			fetched := claudeReading{Body: body, Plan: plan, At: now}
			if card := fetched.Card(now); card.Status == "live" {
				claudeReadingLock.Lock()
				lastClaudeAPIReading = &fetched
				claudeReadingLock.Unlock()
				api = &fetched
			} else {
				failure = card
			}
		}
	}

	snapshot, haveSnapshot := ClaudeSnapshotReading(path, now)
	switch {
	case haveSnapshot && (api == nil || snapshot.At > api.At):
		if api != nil && now-api.At <= claudeReadingLive {
			snapshot = snapshot.over(*api)
		}
		return snapshot.Card(now)
	case api != nil:
		return api.Card(now)
	case asked:
		return failure
	}
	return previous
}

// quotaStatesWithSnapshot is QuotaStates when the snapshot is configured. The Claude
// card is rebuilt on every call because it costs a file read; the Codex and
// Antigravity cards keep QuotaStates' cache and its cold-cache probe.
func quotaStatesWithSnapshot(path string, refresh bool) []Quota {
	quotaCacheLock.Lock()
	cached := append([]Quota(nil), cachedQuotas...)
	probe := refresh || cachedQuotas == nil
	quotaCacheLock.Unlock()

	previous := ClaudeQuotaDefault("waiting")
	others := []Quota{}
	for _, card := range cached {
		if card.Key == "claude" {
			previous = card
		} else {
			others = append(others, card)
		}
	}
	if probe {
		others = ProviderQuotaStates(0)
	}

	quotas := append([]Quota{ClaudeCard(path, probe, previous)}, others...)

	quotaCacheLock.Lock()
	cachedQuotas = append([]Quota(nil), quotas...)
	quotaCacheLock.Unlock()
	return quotas
}
