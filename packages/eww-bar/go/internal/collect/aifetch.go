package collect

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// The impure half of the AI subsystem: the three subprocesses, the one HTTP
// request, and the caches that keep them off the hot path.

const (
	// cedar_ember=1 asks for the reset-credit block, which is left out otherwise.
	claudeUsageURL  = "https://api.anthropic.com/api/oauth/usage?cedar_ember=1"
	claudeOAuthBeta = "oauth-2025-04-20"

	// The two failure statuses that carry a U+2014 em dash. Escaped because a
	// hyphen would look identical in review.
	statusTokenExpired = "token expired \u2014 open Claude Code"
	statusUnauthorized = "unauthorized \u2014 open Claude Code"

	ccusageTimeout     = 20 * time.Second
	claudeHTTPTimeout  = 10 * time.Second
	claudeProbeTimeout = 25 * time.Second
	codexProbeTimeout  = 15 * time.Second
	agyProbeTimeout    = 40 * time.Second

	// agyPrintTimeout is agy's own --print-timeout, inside agyProbeTimeout.
	agyPrintTimeout = "30s"
)

// httpGetText is the seam for the backend's only HTTP request, matching RunText
// and ReadTextFile. Returns the status code and body; a transport failure comes
// back as a non-nil error with status 0.
var httpGetText = func(url string, headers map[string]string, timeout time.Duration) (int, string, error) {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, "", err
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := (&http.Client{Timeout: timeout}).Do(request)
	if err != nil {
		return 0, "", err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return response.StatusCode, "", err
	}
	return response.StatusCode, string(body), nil
}

func ClaudeCredentialsPaths() []string {
	if configDir := Strip(os.Getenv("CLAUDE_CONFIG_DIR")); configDir != "" {
		return []string{filepath.Join(expandUser(configDir), ".credentials.json")}
	}
	return []string{
		expandUser("~/.claude/.credentials.json"),
		expandUser("~/.config/claude/.credentials.json"),
	}
}

// expandUser is pathlib's expanduser for the leading-~ case these paths use.
func expandUser(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == "~" {
		return home
	}
	return filepath.Join(home, path[2:])
}

// ClaudeLoadOAuth is READ ONLY, a hard constraint. Claude Code rotates this token;
// a second writer racing over the refresh token can invalidate the login, so this
// uses the access token as-is, and an expired one sends the request to the Claude
// CLI, which owns the token (claudeUsageFromCLI). Nothing in this package may
// write to these paths.
func ClaudeLoadOAuth() (map[string]any, bool) {
	for _, path := range ClaudeCredentialsPaths() {
		text, ok := ReadTextFile(path)
		if !ok {
			continue
		}
		var data map[string]any
		if !ParseJSON(text, &data) {
			continue
		}
		oauth, isMap := data["claudeAiOauth"].(map[string]any)
		if isMap && pyTruthy(oauth["accessToken"]) {
			return oauth, true
		}
	}
	return nil, false
}

func ClaudeQuotaState() Quota {
	body, plan, failure, ok := claudeFetchUsage()
	if !ok {
		return failure
	}
	return ClaudeQuotaStateFromJSON(body, plan, 0)
}

// claudeFetchUsage is ClaudeQuotaState's request: the usage body and plan, or with
// ok=false the card to show instead.
func claudeFetchUsage() (body string, plan any, failure Quota, ok bool) {
	oauth, ok := ClaudeLoadOAuth()
	if !ok {
		return "", nil, ClaudeQuotaDefault("not logged in"), false
	}

	// Some versions of the credentials file store milliseconds. The threshold
	// is the original's: anything past 1e12 cannot be a plausible second count.
	expiresAt := NumberValue(oauth, "expiresAt")
	if expiresAt > 1e12 {
		expiresAt /= 1000
	}
	if expiresAt > 0 && expiresAt < nowOr(0) {
		return claudeUsageFromCLI(ClaudeQuotaDefault(statusTokenExpired))
	}

	accessToken, _ := oauth["accessToken"].(string)
	status, body, err := httpGetText(claudeUsageURL, map[string]string{
		"Authorization":  "Bearer " + accessToken,
		"anthropic-beta": claudeOAuthBeta,
		"Accept":         "application/json",
		"User-Agent":     "eww-bar",
	}, claudeHTTPTimeout)

	switch {
	case err != nil:
		return "", nil, ClaudeQuotaDefault("unavailable"), false
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return claudeUsageFromCLI(ClaudeQuotaDefault(statusUnauthorized))
	case status >= 400:
		// Everything but 401/403 maps to the generic status.
		return "", nil, ClaudeQuotaDefault("unavailable"), false
	}

	return body, claudePlan(oauth), Quota{}, true
}

func claudePlan(oauth map[string]any) any {
	if plan := oauth["subscriptionType"]; plan != nil {
		return plan
	}
	return "--"
}

// claudeUsageFromCLI is claudeFetchUsage's answer from the Claude CLI's own usage
// report, with failure as the card when the CLI cannot give one either.
func claudeUsageFromCLI(failure Quota) (string, any, Quota, bool) {
	body, plan, ok := ClaudeUsageFromProbe(claudeUsageProbe(claudeProbeTimeout))
	if !ok {
		return "", nil, failure, false
	}
	return body, plan, Quota{}, true
}

// claudeProbeArgs start the CLI as a stream-json session with no hooks, MCP servers
// or transcript, so answering a control request makes no model request.
var claudeProbeArgs = []string{
	"--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
	"--no-session-persistence", "--setting-sources", "user",
	"--settings", `{"disableAllHooks":true}`,
	"--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`,
}

// claudeUsageProbe is the seam for the Claude CLI's usage report. It returns the
// control_response line answering get_usage, or "" when there is none.
var claudeUsageProbe = func(timeout time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "claude", claudeProbeArgs...)
	cmd.Dir = expandUser("~")
	cmd.Env = append(os.Environ(),
		"ENABLE_CLAUDEAI_MCP_SERVERS=false",
		"CLAUDE_CODE_AUTO_CONNECT_IDE=0",
		"CLAUDE_CODE_IDE_SKIP_AUTO_INSTALL=1",
	)
	request := func(id string, body map[string]any) any {
		return map[string]any{"type": "control_request", "request_id": id, "request": body}
	}
	return jsonLineSession(cmd, []any{request("init", map[string]any{"subtype": "initialize"})},
		func(line string) ([]any, bool) {
			var message struct {
				Type     string `json:"type"`
				Response struct {
					RequestID string `json:"request_id"`
				} `json:"response"`
			}
			if json.Unmarshal([]byte(line), &message) != nil || message.Type != "control_response" {
				return nil, false
			}
			switch message.Response.RequestID {
			case "init":
				return []any{request("usage", map[string]any{"subtype": "get_usage", "skip_behaviors": true})}, false
			case "usage":
				return nil, true
			}
			return nil, false
		})
}

// jsonLineSession starts cmd and talks to it in JSON lines: it sends first, then
// shows reply each line the process prints, and reply says what to send next or that
// the line is the answer. It returns the answer, or "" when the process ends first.
func jsonLineSession(cmd *exec.Cmd, first []any, reply func(line string) ([]any, bool)) string {
	cmd.WaitDelay = time.Second
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return ""
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return ""
	}
	if cmd.Start() != nil {
		return ""
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	send := func(messages []any) bool {
		for _, message := range messages {
			encoded, err := json.Marshal(message)
			if err != nil {
				return false
			}
			if _, err := stdin.Write(append(encoded, '\n')); err != nil {
				return false
			}
		}
		return true
	}
	if !send(first) {
		return ""
	}

	reader := bufio.NewReader(stdout)
	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			next, done := reply(line)
			if done {
				return line
			}
			if !send(next) {
				return ""
			}
		}
		if err != nil {
			return ""
		}
	}
}

// codexUsageProbe is the seam for codex app-server's rate limits. It returns the
// JSON-RPC response to account/rateLimits/read, or "" when there is none.
var codexUsageProbe = func(timeout time.Duration) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "codex", "-s", "read-only", "-a", "never", "app-server")
	cmd.Dir = expandUser("~")
	initialize := map[string]any{
		"id": 1, "method": "initialize",
		"params": map[string]any{"clientInfo": map[string]any{"name": "eww-bar", "version": "1"}},
	}
	return jsonLineSession(cmd, []any{initialize}, func(line string) ([]any, bool) {
		var message struct {
			ID any `json:"id"`
		}
		if json.Unmarshal([]byte(line), &message) != nil {
			return nil, false
		}
		switch message.ID {
		case float64(1):
			return []any{
				map[string]any{"method": "initialized", "params": map[string]any{}},
				map[string]any{"id": 2, "method": "account/rateLimits/read"},
			}, false
		case float64(2):
			return nil, true
		}
		return nil, false
	})
}

// agyUsageProbe is the seam for agy's usage report: the stdout of `agy -p /usage
// --output-format json`, or "" when it fails. It runs in a scratch directory with
// BROWSER=true, so a lapsed sign-in cannot open a browser from the bar.
var agyUsageProbe = func(timeout time.Duration) string {
	dir, err := os.MkdirTemp("", "eww-bar-agy-")
	if err != nil {
		return ""
	}
	defer os.RemoveAll(dir)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "agy", "-p", "/usage", "--output-format", "json",
		"--print-timeout", agyPrintTimeout)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "AGY_CLI_DISABLE_AUTO_UPDATE=true", "BROWSER=true")
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// ClaudeUsageFromProbe reads the CLI's get_usage answer: its rate_limits, which have
// the usage API's shape, and the plan.
func ClaudeUsageFromProbe(line string) (body string, plan any, ok bool) {
	var message map[string]any
	if !ParseJSON(line, &message) {
		return "", nil, false
	}
	response, _ := message["response"].(map[string]any)
	if response["subtype"] != "success" {
		return "", nil, false
	}
	usage, _ := response["response"].(map[string]any)
	limits, isMap := usage["rate_limits"].(map[string]any)
	if usage["rate_limits_available"] != true || !isMap {
		return "", nil, false
	}
	encoded, err := json.Marshal(limits)
	if err != nil {
		return "", nil, false
	}
	if plan = usage["subscription_type"]; plan == nil {
		plan = "--"
	}
	return string(encoded), plan, true
}

// ProviderQuotaStates is the Codex and Antigravity cards, from their CLIs' own usage
// reports, asked side by side.
func ProviderQuotaStates(nowEpoch float64) []Quota {
	var codex, agy string
	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		codex = codexUsageProbe(codexProbeTimeout)
	}()
	go func() {
		defer wait.Done()
		agy = agyUsageProbe(agyProbeTimeout)
	}()
	wait.Wait()
	return []Quota{CodexQuotaFromRateLimits(codex, nowEpoch), AntigravityQuotaFromUsage(agy, nowEpoch)}
}

var (
	quotaCacheLock sync.Mutex
	cachedQuotas   []Quota
)

// ResetQuotaCache drops the cached provider cards. For tests.
func ResetQuotaCache() {
	quotaCacheLock.Lock()
	cachedQuotas = nil
	quotaCacheLock.Unlock()

	claudeReadingLock.Lock()
	lastClaudeAPIReading = nil
	claudeReadingLock.Unlock()
}

// QuotaStates is the per-provider cards the AI popup renders: cached, and
// deliberately kept off the background poll.
//
// None of what it produces reaches the bar face -- eww.yuck renders only
// ai_usage.text, from ccusage -- and the popup already sends `eww-barctl ai
// refresh` when it opens, so the probe runs when someone is looking. A cold cache
// always probes, so startup does not leave the popup blank until the backstop.
func QuotaStates(refresh bool) []Quota {
	if path := claudeUsageSnapshotPath(); path != "" {
		return quotaStatesWithSnapshot(path, refresh)
	}
	if !refresh {
		quotaCacheLock.Lock()
		if cachedQuotas != nil {
			cached := append([]Quota(nil), cachedQuotas...)
			quotaCacheLock.Unlock()
			return cached
		}
		quotaCacheLock.Unlock()
	}

	quotas := append([]Quota{ClaudeQuotaState()}, ProviderQuotaStates(0)...)

	quotaCacheLock.Lock()
	cachedQuotas = append([]Quota(nil), quotas...)
	quotaCacheLock.Unlock()
	return quotas
}

var (
	lastAiUsageLock sync.Mutex
	lastAiUsage     *AiUsage
)

// ResetAiUsageCache drops the remembered last-good state. For tests.
func ResetAiUsageCache() {
	lastAiUsageLock.Lock()
	defer lastAiUsageLock.Unlock()
	lastAiUsage = nil
}

// ccusageSinceDays is how far back the report reaches. Long enough to cover the
// monthly rollup with room for a machine that has been off for a while.
const ccusageSinceDays = 45

// ccusageHistoryDays is how far back the History tab's report reaches. Two years,
// well past the 371 days the grid can draw, because ccusage walks every transcript
// whatever the window, so --since only trims the output.
const ccusageHistoryDays = 730

// AiHistoryState folds the fresh report into the durable store and writes it back.
// Reads before it writes and merges rather than replaces, which makes the file a
// ratchet: a day that has aged out of the transcripts survives in the store.
func AiHistoryState(path string) AiHistory {
	since := localTime(nowOr(0) - ccusageHistoryDays*86400).Format("20060102")
	report := RunText(ccusageTimeout, "ccusage",
		"daily", "--json", "--offline",
		"--sections", "daily", "--by-agent", "--since", since,
	)

	merged := MergeHistoryDays(LoadHistory(path), HistoryDaysFromJSON(report))
	if len(merged) == 0 {
		return AiHistoryDefault()
	}
	// Failure here is deliberately not propagated: the grid is already correct in
	// memory, and a read-only state directory should cost persistence, not the tab.
	_ = SaveHistory(path, merged)

	history := HeatmapFromDays(merged, 0)
	// From the fresh report, not the merged store: the question worth answering
	// is whether the CURRENT binary can price what is being run today.
	marked := CcusageMarksUnpriced(RunText(ccusageTimeout, "ccusage", "--version"))
	recent := localTime(nowOr(0) - ccusageSinceDays*86400).Format("2006-01-02")
	history.Warning = WarnUnpriced(UnpricedModels(report, marked, recent))
	return history
}

// SeedQuotaCache is separate from QuotaStates because that function's refresh=true
// path is pinned by recorded cases that expect a probe.
func SeedQuotaCache(quotas []Quota) {
	if len(quotas) == 0 {
		return
	}
	quotaCacheLock.Lock()
	defer quotaCacheLock.Unlock()
	if cachedQuotas == nil {
		cachedQuotas = append([]Quota(nil), quotas...)
	}
}

// CachedQuotas returns the cached cards without ever probing. The distinction from
// QuotaStates(false) is the point: that falls through to a probe on a cold cache,
// which is exactly what the fast startup path must not do.
func CachedQuotas() ([]Quota, bool) {
	quotaCacheLock.Lock()
	defer quotaCacheLock.Unlock()
	if cachedQuotas == nil {
		return nil, false
	}
	return append([]Quota(nil), cachedQuotas...), true
}

// AiUsageFast builds the bar's AI state from the ccusage report alone, because
// AiUsageState publishes once at the end and the quota half costs seconds while
// the ccusage half drives everything on the bar face.
//
// A new function rather than a change to AiUsageState or RefreshAiUsage: both are
// pinned by recorded cases, and RefreshAiUsage's record includes the exact SEQUENCE
// of values it publishes.
func AiUsageFast() AiUsage {
	since := localTime(nowOr(0) - ccusageSinceDays*86400).Format("20060102")
	report := RunText(ccusageTimeout, "ccusage",
		"daily", "--json", "--offline",
		"--sections", "daily,weekly,monthly",
		"--by-agent", "--since", since,
	)

	quotas, cached := CachedQuotas()
	if !cached {
		quotas = QuotaDefaults()
	}
	return ApplyQuotas(AiUsageStateFromJSON(report, 0), quotas)
}

func AiUsageState(refreshQuotas bool) AiUsage {
	since := localTime(nowOr(0) - ccusageSinceDays*86400).Format("20060102")
	report := RunText(ccusageTimeout, "ccusage",
		"daily", "--json", "--offline",
		"--sections", "daily,weekly,monthly",
		"--by-agent", "--since", since,
	)

	value := ApplyQuotas(AiUsageStateFromJSON(report, 0), QuotaStates(refreshQuotas))

	lastAiUsageLock.Lock()
	defer lastAiUsageLock.Unlock()

	if value.Source == "missing" && lastAiUsage != nil {
		// Keep showing the last good numbers rather than blanking the bar, but
		// mark them so the popup can say why they are not moving.
		stale := *lastAiUsage
		stale.Class = "stale"
		stale.Meta.Stale = "true"
		stale.Meta.Status = "stale"
		stale.Tooltip = "AI usage collector is stale\n" + stale.Tooltip
		return stale
	}
	if value.Source != "missing" {
		remembered := value
		lastAiUsage = &remembered
	}
	return value
}

// RefreshAiUsage takes publish rather than the store directly because package state
// imports this one and the dependency cannot run both ways.
//
// refreshQuotas defaults to true at the callers that pass nothing -- the explicit
// ones behind `eww-barctl ai refresh`, which fire as the popup opens. Only the
// background poll opts out, via AiRefreshCycle.
func RefreshAiUsage(current AiUsage, publish func(AiUsage), refreshQuotas bool) (fresh AiUsage) {
	// Flag the refresh immediately so the popup shows a loading indicator over
	// the existing (still valid) data rather than blanking.
	pending := current
	if pending.Meta.Refreshing != "true" {
		pending.Meta.Refreshing = "true"
		publish(pending)
	}

	// Never leave the popup indicator pulsing after a transient failure. Every
	// failure path inside already returns a placeholder, so this recovers only
	// from a genuine bug -- but a stuck indicator is worse than a dropped refresh.
	defer func() {
		if recovered := recover(); recovered != nil {
			fresh = pending
			fresh.Meta.Refreshing = "false"
			publish(fresh)
		}
	}()

	fresh = AiUsageState(refreshQuotas)
	// Redundant today and kept deliberately: mutation testing correctly reports
	// removing this as inert, but it is the one place that guarantees the popup
	// indicator stops, and a permanently pulsing spinner is the worse failure.
	fresh.Meta.Refreshing = "false"
	publish(fresh)
	return fresh
}

// AiRefreshCycle is the callable the background AI poll runs, split by cost: the
// ccusage report drives the bar face and runs every cycle, while the provider
// probes only feed the popup and run every quotaEvery-th, starting with the first
// so startup has quota cards. What the cadence buys is not holding the refresh
// cycle open for seconds, and not spending a provider's rate limit, into an empty
// room.
func AiRefreshCycle(quotaEvery int64) func(AiUsage, func(AiUsage)) AiUsage {
	// Atomic where the original uses itertools.count: a counter that silently
	// missed a tick would show up as the probe running at the wrong cadence.
	var counter atomic.Int64
	return func(current AiUsage, publish func(AiUsage)) AiUsage {
		tick := counter.Add(1) - 1
		return RefreshAiUsage(current, publish, tick%quotaEvery == 0)
	}
}
