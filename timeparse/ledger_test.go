package timeparse

import "path/filepath"

// withoutLedger drops shadow/ledger.jsonl, the release gate's verdict log, which is
// not a tape.
func withoutLedger(paths []string) []string {
	out := paths[:0:0]
	for _, p := range paths {
		if filepath.Base(p) != "ledger.jsonl" {
			out = append(out, p)
		}
	}
	return out
}
