package collect

import (
	"fmt"
	"testing"
)

const quotaTestNow = 1_800_000_000.0

func TestCodexQuotaNamesWindowsByLengthAndShowsTheSoonestReset(t *testing.T) {
	response := fmt.Sprintf(`{"id":2,"result":{
		"rateLimits":{"planType":"plus",
			"primary":{"usedPercent":12,"windowDurationMins":300,"resetsAt":%.0f},
			"secondary":{"usedPercent":85,"windowDurationMins":43200,"resetsAt":%.0f}},
		"rateLimitResetCredits":{"availableCount":2,"credits":[
			{"status":"available","expiresAt":%.0f},
			{"status":"redeemed","expiresAt":%.0f},
			{"status":"available","expiresAt":%.0f}]}}}`,
		quotaTestNow+3600, quotaTestNow+20*86400,
		quotaTestNow+9*86400, quotaTestNow+86400, quotaTestNow+5*86400)

	card := CodexQuotaFromRateLimits(response, quotaTestNow)
	if card.Status != "live" || card.Plan != "Plus" || card.Class != "warning" {
		t.Fatalf("card = %+v, want live, plan Plus, tinted by the 85%% window", card)
	}
	if got := fmt.Sprint(windowLabels(card), windowPercents(card)); got != "[Session Monthly] [12 85]" {
		t.Fatalf("windows = %s, want a 5-hour Session and a 30-day Monthly", got)
	}
	want := "2 available " + middleDot + " expires " + FormatClockTime(quotaTestNow+5*86400)
	if len(card.Meta) != 1 || card.Meta[0].Label != "Manual reset" || card.Meta[0].Value != want {
		t.Fatalf("meta = %+v, want one Manual reset row %q: the soonest still available", card.Meta, want)
	}

	for name, response := range map[string]string{
		"no answer":      "",
		"rpc error":      `{"id":2,"error":{"code":-32600,"message":"not signed in"}}`,
		"no rate limits": `{"id":2,"result":{}}`,
	} {
		if card := CodexQuotaFromRateLimits(response, quotaTestNow); card.Status != "unavailable" {
			t.Fatalf("%s: status = %q, want unavailable", name, card.Status)
		}
	}
}

func TestAntigravityQuotaListsEachPoolsSessionThenWeekly(t *testing.T) {
	iso := func(offset float64) string { return claudeTestISO(quotaTestNow + offset) }
	report := fmt.Sprintf(`{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[
		{"name":"Gemini Models","buckets":[
			{"id":"gemini-weekly","window":"weekly","remaining_fraction":0.75,"reset_time":%q},
			{"id":"gemini-5h","window":"5h","remaining_fraction":0.1,"reset_time":%q}]},
		{"name":"Claude and GPT models","buckets":[
			{"id":"3p-weekly","window":"weekly","remaining_fraction":null},
			{"id":"3p-5h","window":"5h","remaining_fraction":1,"reset_time":%q}]}]}}}`,
		iso(6*86400), iso(3*3600), iso(5*3600))

	card := AntigravityQuotaFromUsage(report, quotaTestNow)
	wantLabels := "[Gemini session Gemini weekly Claude/GPT session Claude/GPT weekly]"
	if got := fmt.Sprint(windowLabels(card)); got != wantLabels {
		t.Fatalf("labels = %s, want %s", got, wantLabels)
	}
	if got := fmt.Sprint(windowPercents(card)); got != "[90 25 0 0]" {
		t.Fatalf("percents = %s, want used = 1 - remaining", got)
	}
	if unknown := card.Windows[3]; unknown.Value != "--" || unknown.Class != "missing" {
		t.Fatalf("weekly with no fraction = %+v, want shown as unknown, not as 0%% used", unknown)
	}
	if card.Status != "live" || card.Class != "critical" {
		t.Fatalf("card = %+v, want live and tinted by the 90%% session", card)
	}

	for name, report := range map[string]string{
		"no answer": "",
		"failure":   `{"status":"FAILURE","command":{"name":"usage"}}`,
	} {
		if card := AntigravityQuotaFromUsage(report, quotaTestNow); card.Status != "unavailable" {
			t.Fatalf("%s: status = %q, want unavailable", name, card.Status)
		}
	}
}
