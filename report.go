package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Throughput struct {
	Completed     int
	WindowSeconds float64
	JobsPerMinute float64
}

func (q *Queue) Summarize() Throughput {
	completed := 0
	var first, last int64
	for _, job := range q.Jobs {
		if job.Status != statusDone {
			continue
		}
		completed++
		if job.CompletedAt == 0 {
			continue
		}
		if first == 0 || job.CompletedAt < first {
			first = job.CompletedAt
		}
		if job.CompletedAt > last {
			last = job.CompletedAt
		}
	}
	window := float64(last-first) / float64(time.Second)
	if window < 1 {
		window = 1
	}
	return Throughput{
		Completed:     completed,
		WindowSeconds: window,
		JobsPerMinute: float64(completed) / window * 60,
	}
}

func (q *Queue) Report() string {
	tp := q.Summarize()
	var b strings.Builder
	fmt.Fprintf(&b, "pending: %d\n", q.PendingCount())
	fmt.Fprintf(&b, "done: %d\n", tp.Completed)
	fmt.Fprintf(&b, "throughput: %.2f jobs/min\n", tp.JobsPerMinute)
	counts := make(map[int]int)
	for _, job := range q.Jobs {
		counts[job.Priority]++
	}
	priorities := make([]int, 0, len(counts))
	for priority := range counts {
		priorities = append(priorities, priority)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(priorities)))
	for _, priority := range priorities {
		fmt.Fprintf(&b, "priority p%d: %d\n", priority, counts[priority])
	}
	return b.String()
}
