package timeparse_test

import (
	"fmt"

	"github.com/Pushkal-Gupta/pgchangeling-timeparse-go/timeparse"
)

func Example() {
	r, _ := timeparse.Parse("1h30m")
	fmt.Println(r) // an int, as in Python
	r, _ = timeparse.Parse("2 days, 5 hours, 34 minutes, 56.5 seconds")
	fmt.Println(r, r.IsFloat) // a float when the seconds are fractional
	r, _ = timeparse.Timeparse("1:30", "minutes")
	fmt.Println(r.Seconds())
	r, _ = timeparse.Parse("next tuesday")
	fmt.Println(r == nil) // None
	// Output:
	// 5400
	// 192896.5 true
	// 5400
	// true
}
