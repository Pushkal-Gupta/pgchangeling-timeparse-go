// Command bench times 100,000 calls of the port's Parse on the strings in
// bench/inputs.json, cycled. Best of five runs.
//
//	go run ./bench
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/Pushkal-Gupta/pgchangeling-timeparse-go/timeparse"
)

const n = 100_000

func main() {
	raw, err := os.ReadFile("bench/inputs.json")
	if err != nil {
		panic(err)
	}
	var inputs []string
	if err := json.Unmarshal(raw, &inputs); err != nil {
		panic(err)
	}
	fmt.Printf("Go %s\n", runtime.Version())
	best := time.Duration(1 << 62)
	for r := 0; r < 5; r++ {
		t := time.Now()
		for i := 0; i < n; i++ {
			if _, err := timeparse.Parse(inputs[i%len(inputs)]); err != nil {
				panic(err)
			}
		}
		if d := time.Since(t); d < best {
			best = d
		}
	}
	fmt.Printf("timeparse %8.1f ms for %d calls\n", float64(best.Microseconds())/1000, n)
}
