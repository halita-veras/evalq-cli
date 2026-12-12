package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func tempCases(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cases.ini")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write cases: %v", err)
	}
	return path
}

func TestParseCasesFile(t *testing.T) {
	path := tempCases(t, "# webhook payloads\npush: {\"ref\":\"refs/heads/main\"}\n; skip\npull_request: {\"action\":\"opened\"}\n")
	cases, err := ParseCasesFile(path)
	if err != nil {
		t.Fatalf("parse cases: %v", err)
	}
	if len(cases) != 2 {
		t.Fatalf("got %d cases, want 2", len(cases))
	}
	if cases[0].Name != "push" || cases[0].Payload != "{\"ref\":\"refs/heads/main\"}" {
		t.Fatalf("unexpected first case: %+v", cases[0])
	}
}

func TestAddCasesAndNextJob(t *testing.T) {
	q := &Queue{}
	path := tempCases(t, "push\npull_request\n")
	added, err := q.AddCasesFile(path, 5, time.Unix(100, 0))
	if err != nil {
		t.Fatalf("add cases: %v", err)
	}
	if added != 2 {
		t.Fatalf("added %d, want 2", added)
	}
	q.Jobs[1].Priority = 7
	next := q.NextJob()
	if next == nil || next.Case != "pull_request" {
		t.Fatalf("next job = %+v, want pull_request", next)
	}
}

func TestRunCompletesPending(t *testing.T) {
	q := &Queue{Jobs: []Job{
		{ID: "a", Case: "push", Priority: 1, Status: statusPending, CreatedAt: 1},
		{ID: "b", Case: "deploy", Priority: 3, Status: statusPending, CreatedAt: 2},
	}}
	done := q.Run(0, time.Unix(10, 0))
	if done != 2 {
		t.Fatalf("done %d, want 2", done)
	}
	if q.PendingCount() != 0 {
		t.Fatalf("pending %d, want 0", q.PendingCount())
	}
	if q.Jobs[1].Status != statusDone {
		t.Fatalf("high priority job status = %s", q.Jobs[1].Status)
	}
}

func TestSummarizeThroughput(t *testing.T) {
	q := &Queue{Jobs: []Job{
		{Status: statusDone, CompletedAt: 1_000_000_000},
		{Status: statusDone, CompletedAt: 3_000_000_000},
		{Status: statusPending},
	}}
	tp := q.Summarize()
	if tp.Completed != 2 {
		t.Fatalf("completed %d, want 2", tp.Completed)
	}
	if tp.WindowSeconds != 2 {
		t.Fatalf("window %.2f, want 2", tp.WindowSeconds)
	}
	if tp.JobsPerMinute != 60 {
		t.Fatalf("throughput %.2f, want 60", tp.JobsPerMinute)
	}
}
