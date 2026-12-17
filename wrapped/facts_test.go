package wrapped

import (
	"testing"
	"time"

	"app/cloud"
)

func TestSummarizeFacts(t *testing.T) {
	entries := []entry{
		deploy("api", "env_1", "deployment.succeeded", "2026-01-01T09:30:00Z", "Happy new year 🎉"),
		deploy("api", "env_1", "build.failed", "2026-01-03T02:10:00Z", "wip"),
		deploy("api", "env_1", "deployment.succeeded", "2026-01-03T02:40:00Z", "Fix checkout"),
		deploy("web", "env_2", "deployment.succeeded", "2026-01-03T06:05:00Z", "Revert checkout"),
		deploy("web", "env_2", "deployment.succeeded", "2026-01-20T15:00:00Z", "Checkout again 🎉"),
	}

	f := summarizeFacts(entries)

	assertEqual(t, "weekend deploys", f.WeekendDeploys, 3)
	assertEqual(t, "early bird", f.EarlyBird.Message, "Revert checkout")
	assertEqual(t, "night owl", f.NightOwl.Message, "Fix checkout")
	assertEqual(t, "holiday", f.Holidays[0], Count{"New Year's Day", 1})
	assertEqual(t, "longest break", *f.LongestBreak, Break{From: "2026-01-03", To: "2026-01-20", Days: 16})
	assertEqual(t, "clean run", f.CleanRun, 3)
	assertEqual(t, "recovery minutes", f.RecoveryMinutes, 30.0)
	assertEqual(t, "most failed app", *f.MostFailedApp, Count{"api", 1})
	assertEqual(t, "top word", f.TopWords[0], Count{"checkout", 3})
	assertEqual(t, "top emoji", f.TopEmoji[0], Count{"🎉", 2})
	assertEqual(t, "lazy commits", f.LazyCommits, 1)
	assertEqual(t, "shortest message", f.ShortestMessage, "wip")
	assertEqual(t, "reverts", f.Reverts, 1)
	assertEqual(t, "busiest hour", *f.BusiestHour, HourSpan{Date: "2026-01-03", Hour: 2, Count: 2})
}

func TestSummarizeFactsWithoutDeploys(t *testing.T) {
	f := summarizeFacts(nil)

	if f.EarlyBird != nil || f.LongestBreak != nil || f.BusiestHour != nil {
		t.Fatalf("expected empty facts, got %+v", f)
	}
}

func deploy(app, envID, status, started, message string) entry {
	at, _ := time.Parse(time.RFC3339, started)
	finished := at.Add(time.Minute)

	return entry{
		app:   app,
		env:   "production",
		envID: envID,
		at:    at,
		deployment: cloud.Deployment{DeploymentAttributes: cloud.DeploymentAttributes{
			Status: status, BranchName: "main", CommitMessage: message, StartedAt: &at, FinishedAt: &finished,
		}},
	}
}

func assertEqual[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}
