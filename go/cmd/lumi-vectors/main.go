// Command lumi-vectors validates a lumi-spec vectors tree (schemas plus
// semantic checks) and exits non-zero on any problem.
//
//	go run ./cmd/lumi-vectors [path/to/vectors]
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/ViniZap4/lumi-spec/go/vectors"
)

func main() {
	root := "../vectors"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	r, err := vectors.Check(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lumi-vectors:", err)
		os.Exit(2)
	}
	for _, p := range r.Problems {
		fmt.Println("FAIL", p)
	}
	fmt.Printf("%d files, families: %s", r.Files, strings.Join(r.Families, ", "))
	if len(r.Unmanaged) > 0 {
		fmt.Printf("; unmanaged (no family.json): %s", strings.Join(r.Unmanaged, ", "))
	}
	fmt.Println()
	if len(r.Problems) > 0 {
		os.Exit(1)
	}
}
