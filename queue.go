package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	statusPending = "pending"
	statusDone    = "done"
)

type Job struct {
	ID          string `json:"id"`
	Case        string `json:"case"`
	Payload     string `json:"payload"`
	Priority    int    `json:"priority"`
	Status      string `json:"status"`
	CreatedAt   int64  `json:"created_at"`
	StartedAt   int64  `json:"started_at,omitempty"`
	CompletedAt int64  `json:"completed_at,omitempty"`
}

type Queue struct {
	Jobs []Job `json:"jobs"`
}

func LoadQueue(path string) (*Queue, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Queue{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read queue: %w", err)
	}
	var q Queue
	if err := json.Unmarshal(data, &q); err != nil {
		return nil, fmt.Errorf("parse queue: %w", err)
	}
	return &q, nil
}

func (q *Queue) Save(path string) error {
	data, err := json.MarshalIndent(q, "", "  ")
	if err != nil {
		return fmt.Errorf("encode queue: %w", err)
	}
	dir := filepath.Dir(path)
	if dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create queue directory: %w", err)
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write queue: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace queue: %w", err)
	}
	return nil
}

type Case struct {
	Name    string
	Payload string
}

func ParseCasesFile(path string) ([]Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open cases: %w", err)
	}
	defer f.Close()

	var cases []Case
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		name, payload := line, ""
		if i := strings.Index(line, ":"); i >= 0 {
			name = strings.TrimSpace(line[:i])
			payload = strings.TrimSpace(line[i+1:])
		}
		if name == "" {
			continue
		}
		cases = append(cases, Case{Name: name, Payload: payload})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read cases: %w", err)
	}
	return cases, nil
}

func (q *Queue) AddCasesFile(path string, priority int, now time.Time) (int, error) {
	cases, err := ParseCasesFile(path)
	if err != nil {
		return 0, err
	}
	for i, c := range cases {
		q.Jobs = append(q.Jobs, Job{
			ID:        fmt.Sprintf("job-%d-%d", now.UnixNano(), i),
			Case:      c.Name,
			Payload:   c.Payload,
			Priority:  priority,
			Status:    statusPending,
			CreatedAt: now.UnixNano(),
		})
	}
	return len(cases), nil
}

func (q *Queue) NextJob() *Job {
	var best *Job
	for i := range q.Jobs {
		job := &q.Jobs[i]
		if job.Status != statusPending {
			continue
		}
		if best == nil || job.Priority > best.Priority || (job.Priority == best.Priority && job.CreatedAt < best.CreatedAt) {
			best = job
		}
	}
	return best
}

func (q *Queue) Run(pace time.Duration, now time.Time) int {
	done := 0
	for {
		job := q.NextJob()
		if job == nil {
			break
		}
		job.Status = statusDone
		job.StartedAt = now.UnixNano()
		if pace > 0 {
			time.Sleep(pace)
		}
		job.CompletedAt = time.Now().UnixNano()
		done++
	}
	return done
}

func (q *Queue) PendingCount() int {
	count := 0
	for _, job := range q.Jobs {
		if job.Status == statusPending {
			count++
		}
	}
	return count
}
