package timeparse

// Checks that the tapes in shadow/ are the ones shadow/verification.json describes: the
// same SHA-256 and the same number of calls, all of which the port matches.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestVerificationRecord(t *testing.T) {
	raw, err := os.ReadFile("../shadow/verification.json")
	if err != nil {
		t.Fatal(err)
	}
	var rec struct {
		Tapes []struct {
			File    string `json:"file"`
			SHA256  string `json:"sha256"`
			Calls   int    `json:"calls"`
			Matched int    `json:"matched"`
		} `json:"tapes"`
	}
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatal(err)
	}
	onDisk, _ := filepath.Glob("../shadow/*.jsonl")
	onDisk = withoutLedger(onDisk)
	if len(rec.Tapes) != len(onDisk) {
		t.Errorf("verification.json lists %d tapes, shadow/ has %d", len(rec.Tapes), len(onDisk))
	}
	for _, tape := range rec.Tapes {
		data, err := os.ReadFile(filepath.Join("..", tape.File))
		if err != nil {
			t.Error(err)
			continue
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != tape.SHA256 {
			t.Errorf("%s: sha256 %s, verification.json says %s", tape.File, got, tape.SHA256)
		}
		lines := 0
		for _, l := range bytes.Split(data, []byte("\n")) {
			if len(bytes.TrimSpace(l)) > 0 {
				lines++
			}
		}
		if lines != tape.Calls || tape.Matched != tape.Calls {
			t.Errorf("%s: %d calls on the tape, verification.json says %d calls, %d matched",
				tape.File, lines, tape.Calls, tape.Matched)
		}
	}
}
