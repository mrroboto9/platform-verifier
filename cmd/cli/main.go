// Command cli is a thin wrapper: read one argument, delegate to the
// verifier package, print the verdict, speak the exit code.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mrroboto9/platform-verifier/internal/verifier"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: verifier <proposed-value>")
		os.Exit(2)
	}
	v := verifier.Judge(os.Args[1])
	out, _ := json.Marshal(v)
	fmt.Println(string(out))
	if !v.Valid {
		os.Exit(1)
	}
}
