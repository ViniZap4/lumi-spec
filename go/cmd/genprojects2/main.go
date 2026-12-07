// Command genprojects2 writes vectors/projects2/*.json (SPEC-PROJECTS-V2
// §10) from the hand-written cases in this directory. Every case states
// its EXPECTED result by hand (a rank string, the frontmatter keys an op
// leaves, a resolved path); the generator runs the reference code,
// refuses to write anything when it disagrees with a hand case (or when
// an op's inverse does not restore the input, or a re-run is not a
// no-op), and records the planner's full output as the conformance data.
// Run from the repo root: go -C go run ./cmd/genprojects2
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
)

var failed int

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "FAIL "+format+"\n", a...)
	failed++
}

func norm(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func eq(a, b any) bool { return reflect.DeepEqual(norm(a), norm(b)) }

func write(dir, name string, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644); err != nil {
		panic(err)
	}
}

func main() {
	dir := "../vectors/projects2"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	files := map[string]any{
		"rank.json":        rankFile(),
		"refs.json":        refsFile(),
		"query.json":       queryFile(),
		"capture.json":     captureFile(),
		"tree.json":        treeFile(),
		"registry.json":    registryFile(),
		"ops.json":         opsFile(),
		"migrate.json":     migrateFile(),
		"concurrency.json": concurrencyFile(),
		"shard.json":       shardFile(),
		"rules.json":       p01File(rulesCases()),
		"adopt.json":       p01File(adoptCases()),
		"relocate.json":    p01File(relocateCases()),
		"index.json":       indexFile(),
	}
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "%d hand case(s) disagree with the reference code: nothing written\n", failed)
		os.Exit(1)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		write(dir, n, files[n])
	}
	fmt.Printf("wrote %d files to %s\n", len(names), dir)
}
