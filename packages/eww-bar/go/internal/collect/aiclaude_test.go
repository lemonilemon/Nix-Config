package collect

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

const (
	claudeTestNow      = 1_800_000_000.0
	claudeTestSnapshot = "/state/usage-snapshot.json"
	claudeTestCreds    = "/cfg/.credentials.json"
)

func claudeTestISO(epoch float64) string {
	return time.Unix(int64(epoch), 0).UTC().Format("2006-01-02T15:04:05.000Z")
}

func claudeTestCredentials(expiresAt float64) string {
	return fmt.Sprintf(`{"claudeAiOauth":{"accessToken":"token","expiresAt":%d,"subscriptionType":"max"}}`,
		int64(expiresAt*1000))
}

func claudeTestSnapshotJSON(at, fivePercent, fiveReset, sevenPercent, sevenReset float64) string {
	return fmt.Sprintf(`{"updated_at":%q,"five_hour":{"used_percentage":%g,"resets_at":%q},"seven_day":{"used_percentage":%g,"resets_at":%q}}`,
		claudeTestISO(at), fivePercent, claudeTestISO(fiveReset), sevenPercent, claudeTestISO(sevenReset))
}

var claudeTestAPIBody = fmt.Sprintf(`{"five_hour":{"utilization":50,"resets_at":%q},"seven_day":{"utilization":60,"resets_at":%q}}`,
	claudeTestISO(claudeTestNow+3*3600), claudeTestISO(claudeTestNow+3*86400))

// installClaudeFixture returns a counter of usage API requests.
func installClaudeFixture(t *testing.T, fixture map[string]string) *int {
	t.Helper()
	fixture["now"] = fmt.Sprintf("%.0f", claudeTestNow)
	fixture["env.CLAUDE_CONFIG_DIR"] = "/cfg"
	restore := InstallFixture(fixture)
	ResetQuotaCache()

	requests := 0
	fixtureHTTP := httpGetText
	httpGetText = func(url string, headers map[string]string, timeout time.Duration) (int, string, error) {
		requests++
		return fixtureHTTP(url, headers, timeout)
	}
	t.Cleanup(func() {
		httpGetText = fixtureHTTP
		restore()
		ResetQuotaCache()
	})
	return &requests
}

func windowPercents(card Quota) []int {
	percents := make([]int, len(card.Windows))
	for i, window := range card.Windows {
		percents[i] = window.Percent
	}
	return percents
}

func windowLabels(card Quota) []string {
	labels := make([]string, len(card.Windows))
	for i, window := range card.Windows {
		labels[i] = window.Label
	}
	return labels
}

// claudeTestFableBody is an API answer carrying what the snapshot never does: a
// model's weekly limit and a reset credit.
var claudeTestFableBody = fmt.Sprintf(`{"five_hour":{"utilization":50,"resets_at":%q},"seven_day":{"utilization":60,"resets_at":%q},`+
	`"limits":[{"kind":"weekly_scoped","percent":85,"resets_at":%q,"scope":{"model":{"display_name":"Fable"}}}],`+
	`"cedar_ember":{"eligible":true,"grants":[{"id":"g1","resets_left":1,"usable_now":true,"type":"weekly"}]}}`,
	claudeTestISO(claudeTestNow+3*3600), claudeTestISO(claudeTestNow+3*86400), claudeTestISO(claudeTestNow+3*86400))

func TestClaudeCardAsksTheAPIBesideAFreshSnapshot(t *testing.T) {
	requests := installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds:    claudeTestCredentials(claudeTestNow + 3600),
		"file\x1f" + claudeTestSnapshot: claudeTestSnapshotJSON(claudeTestNow-120, 23, claudeTestNow+3600, 41, claudeTestNow+86400),
		"http.body":                     claudeTestAPIBody,
	})

	card := ClaudeCard(claudeTestSnapshot, true, ClaudeQuotaDefault("waiting"))
	if *requests != 1 {
		t.Fatalf("usage API requests = %d, want 1: only the API reports model limits and reset credits", *requests)
	}
	if card.Status != "live" || card.Plan != "Max" || fmt.Sprint(windowPercents(card)) != "[50 60]" {
		t.Fatalf("card = %+v, want the newer API reading [50 60], plan Max", card)
	}
}

func TestClaudeCardLaysANewerSnapshotOverARecentAPIReading(t *testing.T) {
	takenAt := claudeTestNow - 60
	requests := installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds:    claudeTestCredentials(claudeTestNow + 3600),
		"file\x1f" + claudeTestSnapshot: claudeTestSnapshotJSON(takenAt, 23, claudeTestNow+3600, 41, claudeTestNow+86400),
	})
	lastClaudeAPIReading = &claudeReading{Body: claudeTestFableBody, Plan: "max", At: claudeTestNow - 180}

	card := ClaudeCard(claudeTestSnapshot, true, ClaudeQuotaDefault("waiting"))
	if *requests != 0 {
		t.Fatalf("usage API requests = %d, want 0 while its last answer is under 5 minutes old", *requests)
	}
	if fmt.Sprint(windowLabels(card)) != "[Session Weekly Fable weekly]" || fmt.Sprint(windowPercents(card)) != "[23 41 85]" {
		t.Fatalf("windows = %v %v, want the snapshot's session and weekly beside the API's Fable limit", windowLabels(card), windowPercents(card))
	}
	if len(card.Meta) != 1 || card.Meta[0].Label != "Weekly reset" || card.Updated != clockHHMM(takenAt) {
		t.Fatalf("card = %+v, want the API's reset credit, updated at the snapshot", card)
	}
}

func TestClaudeQuotaStateReadsModelLimitsAndResetCredits(t *testing.T) {
	iso := func(offset float64) string { return claudeTestISO(claudeTestNow + offset) }
	body := fmt.Sprintf(`{
		"five_hour":{"utilization":10,"resets_at":%q},
		"seven_day":{"utilization":20,"resets_at":%q},
		"seven_day_opus":{"utilization":30,"resets_at":%q},
		"limits":[
			{"kind":"session","percent":10,"scope":null},
			{"kind":"weekly_scoped","percent":31,"scope":{"model":{"display_name":"Opus"}}},
			{"kind":"weekly_scoped","percent":85,"resets_at":%q,"scope":{"model":{"display_name":"Fable"}}}
		],
		"cedar_ember":{"eligible":true,"grants":[
			{"id":"a","resets_left":1,"usable_now":true,"type":"weekly","ends_at":%q},
			{"id":"b","resets_left":1,"usable_now":true,"clears":["seven_day"],"ends_at":%q},
			{"id":"c","resets_left":1,"usable_now":true,"gives_back_weekly":true,"ends_at":null},
			{"id":"d","resets_left":1,"usable_now":true,"paused":true,"type":"full"},
			{"id":"e","resets_left":1,"usable_now":false,"type":"full"},
			{"id":"f","resets_left":1,"usable_now":true,"type":"full","ends_at":%q},
			{"id":"g","resets_left":0,"usable_now":true,"type":"session"}
		]}}`,
		iso(3600), iso(86400), iso(86400), iso(2*86400), iso(2*86400), iso(86400), iso(-60))

	card := ClaudeQuotaStateFromJSON(body, "max", claudeTestNow)
	if got := fmt.Sprint(windowLabels(card)); got != "[Session Weekly Opus weekly Fable weekly]" {
		t.Fatalf("window labels = %s, want the named windows, then Fable once, with Opus not repeated", got)
	}
	if card.Windows[3].Percent != 85 || card.Class != "warning" {
		t.Fatalf("card = %+v, want Fable at 85%% tinting the card", card)
	}
	want := []QuotaMeta{
		{Label: "Weekly reset", Value: "2 available " + middleDot + " expires " + FormatClockTime(claudeTestNow+86400)},
		{Label: "Fable reset", Value: "1 available"},
	}
	if len(card.Meta) != len(want) {
		t.Fatalf("meta = %+v, want only usable, unexpired, unpaused credits: %+v", card.Meta, want)
	}
	for i, row := range want {
		if card.Meta[i].Label != row.Label || card.Meta[i].Value != row.Value {
			t.Fatalf("meta[%d] = %+v, want %+v", i, card.Meta[i], row)
		}
	}

	if meta := ClaudeResetCreditMeta(map[string]any{"eligible": false, "grants": []any{}}, claudeTestNow); len(meta) != 0 {
		t.Fatalf("meta = %+v, want none for an ineligible account", meta)
	}
}

func TestClaudeCardAsksTheCLIWhenTheTokenHasExpired(t *testing.T) {
	answer := func(available bool) string {
		return fmt.Sprintf(`{"type":"control_response","response":{"subtype":"success","request_id":"usage","response":`+
			`{"subscription_type":"max","rate_limits_available":%t,"rate_limits":{"five_hour":{"utilization":30,"resets_at":%q},"seven_day":{"utilization":70,"resets_at":%q}}}}}`,
			available, claudeTestISO(claudeTestNow+3600), claudeTestISO(claudeTestNow+86400))
	}

	requests := installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds: claudeTestCredentials(claudeTestNow - 60),
		"claude.probe":               answer(true),
	})
	card := ClaudeCard(claudeTestSnapshot, true, ClaudeQuotaDefault("waiting"))
	if *requests != 0 || !strings.Contains(strings.Join(FixtureJournal(), "\n"), "claude-probe") {
		t.Fatalf("usage API requests = %d, journal = %q, want the CLI asked instead of the API", *requests, FixtureJournal())
	}
	if card.Status != "live" || card.Plan != "Max" || fmt.Sprint(windowPercents(card)) != "[30 70]" {
		t.Fatalf("card = %+v, want the CLI's live [30 70], plan Max", card)
	}

	installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds: claudeTestCredentials(claudeTestNow - 60),
		"claude.probe":               answer(false),
	})
	if card := ClaudeCard(claudeTestSnapshot, true, ClaudeQuotaDefault("waiting")); card.Status != statusTokenExpired {
		t.Fatalf("status = %q, want %q when the CLI has no rate limits either", card.Status, statusTokenExpired)
	}
}

func TestClaudeCardAsksTheAPIWhenTheSnapshotIsOld(t *testing.T) {
	requests := installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds:    claudeTestCredentials(claudeTestNow + 3600),
		"file\x1f" + claudeTestSnapshot: claudeTestSnapshotJSON(claudeTestNow-20*60, 23, claudeTestNow+3600, 41, claudeTestNow+86400),
		"http.body":                     claudeTestAPIBody,
	})

	card := ClaudeCard(claudeTestSnapshot, true, ClaudeQuotaDefault("waiting"))
	if *requests != 1 {
		t.Fatalf("usage API requests = %d, want 1", *requests)
	}
	if got := windowPercents(card); fmt.Sprint(got) != "[50 60]" || card.Updated != clockHHMM(claudeTestNow) {
		t.Fatalf("card = %+v, want the API's [50 60] updated now", card)
	}
}

func TestClaudeCardLeavesTheAPIAloneOffTheProbeTick(t *testing.T) {
	requests := installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds:    claudeTestCredentials(claudeTestNow + 3600),
		"file\x1f" + claudeTestSnapshot: claudeTestSnapshotJSON(claudeTestNow-20*60, 23, claudeTestNow+3600, 41, claudeTestNow+86400),
		"http.body":                     claudeTestAPIBody,
	})

	card := ClaudeCard(claudeTestSnapshot, false, ClaudeQuotaDefault("waiting"))
	if *requests != 0 {
		t.Fatalf("usage API requests = %d, want 0 without allowAPI", *requests)
	}
	if card.Status != "live" || fmt.Sprint(windowPercents(card)) != "[23 41]" {
		t.Fatalf("card = %+v, want the snapshot, still live", card)
	}
}

func TestClaudeCardPrefersTheNewerAPIReading(t *testing.T) {
	requests := installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds:    claudeTestCredentials(claudeTestNow + 3600),
		"file\x1f" + claudeTestSnapshot: claudeTestSnapshotJSON(claudeTestNow-20*60, 23, claudeTestNow+3600, 41, claudeTestNow+86400),
		"http.body":                     claudeTestAPIBody,
	})

	ClaudeCard(claudeTestSnapshot, true, ClaudeQuotaDefault("waiting"))
	card := ClaudeCard(claudeTestSnapshot, false, ClaudeQuotaDefault("waiting"))
	if *requests != 1 {
		t.Fatalf("usage API requests = %d, want 1 across both calls", *requests)
	}
	if got := windowPercents(card); fmt.Sprint(got) != "[50 60]" {
		t.Fatalf("window percents = %v, want the newer API reading [50 60]", got)
	}
}

func TestClaudeCardShowsAnOldReadingAsOfWithPassedResetsAtZero(t *testing.T) {
	takenAt := claudeTestNow - 2*3600
	requests := installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds:    claudeTestCredentials(claudeTestNow - 60),
		"file\x1f" + claudeTestSnapshot: claudeTestSnapshotJSON(takenAt, 40, claudeTestNow-3600, 41, claudeTestNow+3*86400),
	})

	card := ClaudeCard(claudeTestSnapshot, true, ClaudeQuotaDefault("waiting"))
	if *requests != 0 {
		t.Fatalf("usage API requests = %d, want 0 with an expired token", *requests)
	}
	if want := "as of " + restoredClock(takenAt, claudeTestNow); card.Status != want {
		t.Fatalf("status = %q, want %q", card.Status, want)
	}
	session, weekly := card.Windows[0], card.Windows[1]
	if session.Percent != 0 || session.Remaining != "--" || session.Reset != "--" {
		t.Fatalf("session window = %+v, want 0%% with no countdown after its reset", session)
	}
	if weekly.Percent != 41 || weekly.Remaining != FormatRemaining(3*86400) {
		t.Fatalf("weekly window = %+v, want 41%% resetting in %s", weekly, FormatRemaining(3*86400))
	}
}

func TestClaudeCardWithoutAReadingKeepsTheAPIFailure(t *testing.T) {
	installClaudeFixture(t, map[string]string{
		"file\x1f" + claudeTestCreds: claudeTestCredentials(claudeTestNow - 60),
	})

	if card := ClaudeCard(claudeTestSnapshot, true, ClaudeQuotaDefault("waiting")); card.Status != statusTokenExpired {
		t.Fatalf("status = %q, want %q", card.Status, statusTokenExpired)
	}
	previous := ClaudeQuotaDefault("as of Jan 2")
	if card := ClaudeCard(claudeTestSnapshot, false, previous); card.Status != previous.Status {
		t.Fatalf("status = %q, want the previous card's %q", card.Status, previous.Status)
	}
}

func TestClaudeSnapshotReadingRejectsUnusableFiles(t *testing.T) {
	for name, text := range map[string]string{
		"garbage":       "{not json",
		"no timestamp":  `{"five_hour":{"used_percentage":10,"resets_at":null}}`,
		"no windows":    fmt.Sprintf(`{"updated_at":%q}`, claudeTestISO(claudeTestNow)),
		"null percents": fmt.Sprintf(`{"updated_at":%q,"five_hour":{"used_percentage":null,"resets_at":null}}`, claudeTestISO(claudeTestNow)),
	} {
		t.Run(name, func(t *testing.T) {
			installClaudeFixture(t, map[string]string{"file\x1f" + claudeTestSnapshot: text})
			if reading, ok := ClaudeSnapshotReading(claudeTestSnapshot, claudeTestNow); ok {
				t.Fatalf("got a reading %+v, want none", reading)
			}
		})
	}
}

func TestQuotaStatesWithSnapshotProbesOpenusageOnlyOnRefresh(t *testing.T) {
	installClaudeFixture(t, map[string]string{
		"env.EWW_BAR_CLAUDE_USAGE_SNAPSHOT": claudeTestSnapshot,
		"file\x1f" + claudeTestCreds:        claudeTestCredentials(claudeTestNow + 3600),
		"file\x1f" + claudeTestSnapshot:     claudeTestSnapshotJSON(claudeTestNow-60, 23, claudeTestNow+3600, 41, claudeTestNow+86400),
	})
	probes := func() int {
		count := 0
		for _, entry := range FixtureJournal() {
			if strings.HasPrefix(entry, "run\x1fopenusage-cli\x1fprobe") {
				count++
			}
		}
		return count
	}

	first := QuotaStates(true)
	second := QuotaStates(false)
	if probes() != 1 {
		t.Fatalf("openusage probes = %d, want 1: only the refresh probes", probes())
	}
	if len(first) != 1+len(openusageProviders) || len(second) != len(first) {
		t.Fatalf("card counts = %d then %d, want %d", len(first), len(second), 1+len(openusageProviders))
	}
	if second[0].Key != "claude" || fmt.Sprint(windowPercents(second[0])) != "[23 41]" {
		t.Fatalf("claude card = %+v, want it rebuilt from the snapshot", second[0])
	}
}
