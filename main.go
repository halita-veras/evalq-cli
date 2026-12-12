package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

const defaultQueuePath = "evalq.json"

func main() {
	if err := runCLI(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "evalq:", err)
		os.Exit(1)
	}
}

func runCLI(args []string) error {
	if len(args) == 0 {
		printUsage()
		return errors.New("missing command")
	}
	switch args[0] {
	case "add":
		return addCommand(args[1:])
	case "run":
		return runCommand(args[1:])
	case "report":
		return reportCommand(args[1:])
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage() {
	fmt.Fprintln(os.Stdout, `usage: evalq <command> [flags]

commands:
  add <cases.ini>   enqueue cases from an INI-style file
  run               mark pending jobs done in priority order
  report            print pending/done counts and throughput`)
}

func addCommand(args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	queuePath := fs.String("queue", defaultQueuePath, "queue file")
	priority := fs.Int("prio", 1, "job priority from 1 to 10")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("add needs one cases.ini path")
	}
	if *priority < 1 || *priority > 10 {
		return errors.New("priority must be between 1 and 10")
	}
	q, err := LoadQueue(*queuePath)
	if err != nil {
		return err
	}
	added, err := q.AddCasesFile(fs.Arg(0), *priority, time.Now())
	if err != nil {
		return err
	}
	if err := q.Save(*queuePath); err != nil {
		return err
	}
	fmt.Printf("added %d jobs at priority %d\n", added, *priority)
	return nil
}

func runCommand(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	queuePath := fs.String("queue", defaultQueuePath, "queue file")
	pace := fs.Duration("pace", 0, "delay between jobs, e.g. 10ms")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("run takes no positional arguments")
	}
	q, err := LoadQueue(*queuePath)
	if err != nil {
		return err
	}
	done := q.Run(*pace, time.Now())
	if err := q.Save(*queuePath); err != nil {
		return err
	}
	fmt.Printf("completed %d jobs\n", done)
	return nil
}

func reportCommand(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	queuePath := fs.String("queue", defaultQueuePath, "queue file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("report takes no positional arguments")
	}
	q, err := LoadQueue(*queuePath)
	if err != nil {
		return err
	}
	fmt.Print(q.Report())
	return nil
}
