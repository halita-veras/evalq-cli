# evalq-cli

`evalq` is a file-backed evaluation job queue. Cases are read from an INI-style list, tagged with a priority, and drained in priority order. The report command estimates throughput from job completion timestamps.

## Quick start

```
go install github.com/halita-veras/evalq-cli@latest
evalq add cases.ini --prio 5
evalq run --pace 10ms
evalq report
```

The default queue file is `evalq.json`; use `--queue` to keep separate queues for different webhook batches.

## Commands and flags

| Command | Flag | Default | Meaning |
| --- | --- | --- | --- |
| `add` | `--prio` | `1` | Priority from 1 (low) to 10 (high). |
| `add` | `--queue` | `evalq.json` | Queue file to update. |
| `run` | `--pace` | `0` | Delay between completed jobs, e.g. `10ms`. |
| `run` | `--queue` | `evalq.json` | Queue file to drain. |
| `report` | `--queue` | `evalq.json` | Queue file to summarize. |

Exit codes are intentionally small:

| Exit | Meaning |
| --- | --- |
| `0` | Command completed. |
| `1` | Invalid command, flag, priority, or queue file. |

## Case file

Each non-empty line is a case. A colon separates the case name from an optional payload; lines beginning with `#` or `;` are ignored.

```
# webhook payload cases
push: {"ref":"refs/heads/main"}
pull_request: {"action":"opened"}
deployment: {"environment":"staging"}
```

Adding that file with `--prio 5` prints:

```
added 3 jobs at priority 5
```

## Output

`report` prints pending and completed counts, throughput in jobs per minute, and a priority histogram. Throughput uses the span between the earliest and latest completion timestamps, with a one-second floor to avoid division by zero.

```
pending: 0
done: 3
throughput: 180.00 jobs/min
priority p5: 3
```

## Tests

```
go test ./...
```

The tests cover case parsing, priority selection, queue draining, and the throughput calculation.
