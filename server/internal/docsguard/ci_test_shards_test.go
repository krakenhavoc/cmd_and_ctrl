package docsguard_test

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// shardScript is scripts/ci-test-shard.sh relative to this package.
const shardScript = "../../../scripts/ci-test-shard.sh"

// ciWorkflow is the CI workflow relative to this package.
const ciWorkflow = "../../../.github/workflows/ci-cd.yml"

// matrixLine is the one line in ci-cd.yml that lists server-test's shards.
var matrixLine = regexp.MustCompile(`(?m)^\s*shard:\s*\[([^\]]*)\]\s*$`)

// TestCITestShardsCoverEveryPackageOnce is #2766's guard on the sharded
// `server-test` job: no test is lost and none runs twice. The shards come
// from scripts/ci-test-shard.sh, which pins the heavy packages, gives
// a package of many serial tests to one or more -part=I/N shards, and puts everything else in `rest`. This
// test checks that every package in `go list ./...` is run by exactly
// one shard, or by exactly the parts 1/N to N/N of it, each running that
// package alone; that no shard runs anything else; and that
// the workflow's matrix runs exactly the script's shards, in its order.
func TestCITestShardsCoverEveryPackageOnce(t *testing.T) {
	t.Parallel()
	names := lines(t, runShardScript(t, "--names"))
	if len(names) < 2 {
		t.Fatalf("%s --names listed %v; expected at least one pinned shard and rest", shardScript, names)
	}
	// Every shard's answer runs `go list ./...`; ask for them all at
	// once, beside this test's own go list, instead of one by one (#10342).
	prefetched := make(chan struct{})
	go func() {
		defer close(prefetched)
		prefetchShardScript(names)
	}()
	defer func() { <-prefetched }()

	listCmd := exec.Command("go", "list", "./...")
	listCmd.Dir = serverRoot
	out, err := listCmd.Output()
	if err != nil {
		t.Fatalf("go list ./...: %v", err)
	}
	want := lines(t, string(out))

	// parts[pkg] collects the -part flag of each shard of pkg.
	seen := map[string]string{}
	parts := map[string][]string{}
	for _, name := range names {
		var flags, pkgs []string
		for _, arg := range lines(t, runShardScript(t, name)) {
			if arg == "-race" {
				continue // TestOnlyCardPackagesSkipTheRaceDetector
			}
			if strings.HasPrefix(arg, "-") {
				flags = append(flags, arg)
			} else {
				pkgs = append(pkgs, arg)
			}
		}
		if len(pkgs) == 0 {
			t.Errorf("shard %q runs no packages", name)
			continue
		}
		if len(flags) > 0 {
			if len(flags) != 1 || len(pkgs) != 1 || !strings.HasPrefix(flags[0], "-part=") {
				t.Errorf("shard %q is %v %v; a parallel shard is one -part= flag and one package", name, flags, pkgs)
				continue
			}
			parts[pkgs[0]] = append(parts[pkgs[0]], flags[0])
			if other, dup := seen[pkgs[0]]; dup && len(parts[pkgs[0]]) == 1 {
				t.Errorf("%s is in both shard %q and parallel shard %q", pkgs[0], other, name)
			}
			seen[pkgs[0]] = name
			continue
		}
		for _, pkg := range pkgs {
			if other, dup := seen[pkg]; dup {
				t.Errorf("%s is in both shard %q and shard %q", pkg, other, name)
			}
			seen[pkg] = name
		}
	}
	for pkg, fs := range parts {
		for i, f := range fs {
			if want := fmt.Sprintf("-part=%d/%d", i+1, len(fs)); f != want {
				t.Errorf("%s runs as %v; part %d should be %s, or a test can fall between shards", pkg, fs, i+1, want)
			}
		}
	}
	for _, pkg := range want {
		if _, ok := seen[pkg]; !ok {
			t.Errorf("%s is in go list ./... but in no CI test shard", pkg)
		}
	}
	listed := map[string]bool{}
	for _, pkg := range want {
		listed[pkg] = true
	}
	for pkg, name := range seen {
		if !listed[pkg] {
			t.Errorf("shard %q runs %s, which go list ./... does not list", name, pkg)
		}
	}

	raw, err := os.ReadFile(ciWorkflow)
	if err != nil {
		t.Fatalf("read %s: %v", ciWorkflow, err)
	}
	m := matrixLine.FindAllStringSubmatch(string(raw), -1)
	if len(m) != 1 {
		t.Fatalf("%s should have exactly one `shard: [...]` matrix line (server-test's), found %d", ciWorkflow, len(m))
	}
	var matrix []string
	for _, s := range strings.Split(m[0][1], ",") {
		matrix = append(matrix, strings.Trim(strings.TrimSpace(s), `"'`))
	}
	if strings.Join(matrix, ",") != strings.Join(names, ",") {
		t.Errorf("server-test's matrix in %s is %v, but %s --names is %v; a shard the matrix "+
			"does not run is a set of packages CI never tests", ciWorkflow, matrix, shardScript, names)
	}
}

// TestOnlyCardPackagesSkipTheRaceDetector is #7508's guard: a shard runs
// without -race only if every package in it is one of the serial card
// packages, the workflow does not add or drop the flag itself, and the
// nightly runs each such shard under -race.
func TestOnlyCardPackagesSkipTheRaceDetector(t *testing.T) {
	t.Parallel()
	const internal = "github.com/krakenhavoc/cmd_and_ctrl/server/internal/"
	card := func(pkg string) bool {
		return pkg == internal+"cards/effects" || strings.HasPrefix(pkg, internal+"cards/effects/") ||
			pkg == internal+"cards/coverage" || pkg == internal+"deckcoverage"
	}
	nightly, err := os.ReadFile("../../../.github/workflows/e2e-nightly.yml")
	if err != nil {
		t.Fatal(err)
	}
	racing := map[string]bool{}
	for _, name := range lines(t, runShardScript(t, "--names")) {
		args := lines(t, runShardScript(t, name))
		if args[0] == "-race" {
			for _, a := range args[1:] {
				racing[a] = true
			}
			continue
		}
		for _, a := range args {
			if !card(a) {
				t.Errorf("shard %q runs %s without -race; only the card packages may skip it", name, a)
			}
		}
		if !strings.Contains(string(nightly), "args=$(../scripts/ci-test-shard.sh "+name+")\n          go test -race ") {
			t.Errorf("shard %q runs without -race, and e2e-nightly.yml does not run it with -race", name)
		}
	}
	// It holds TestCachedLookupDefConcurrent, which is written for -race.
	if !racing[internal+"cards/effects/tests/cr"] {
		t.Error("cards/effects/tests/cr runs in no -race shard")
	}
	ci, err := os.ReadFile(ciWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ci), "../scripts/go-test-parallel.sh $SHARD_ARGS 2>&1 | tee \"$RUNNER_TEMP/go-test.log\"; exit ;;") {
		t.Errorf("%s no longer hands a -part shard to go-test-parallel.sh with all its arguments", ciWorkflow)
	}
	if !strings.Contains(string(ci), "\n          go test -cover -timeout 30m $SHARD_ARGS 2>&1 | tee \"$RUNNER_TEMP/go-test.log\"\n") {
		t.Errorf("%s no longer runs a shard as `go test -cover -timeout 30m $SHARD_ARGS`; "+
			"-race comes from %s, so check it still reaches every other shard", ciWorkflow, shardScript)
	}
}

// shardScriptOut keeps each argument's output for the test binary's
// life. Every call runs `go list ./...`, which takes seconds,
// and the two guards above asked for the same ten answers twice. A failed
// call is not kept: it fails its test and is run again by the next one.
// shardScriptArg holds one lock per argument, so the script runs for
// different arguments at once and only once for each (#10342).
var (
	shardScriptMu  sync.Mutex
	shardScriptOut = map[string]string{}
	shardScriptArg = map[string]*sync.Mutex{}
)

func runShardScript(t *testing.T, arg string) string {
	t.Helper()
	out, err := shardScriptRun(arg)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// prefetchShardScript runs the script for every argument at once and
// keeps each answer that succeeds. A failure is left for runShardScript
// to run again and report in the test that asks.
func prefetchShardScript(args []string) {
	var wg sync.WaitGroup
	for _, arg := range args {
		wg.Go(func() { _, _ = shardScriptRun(arg) })
	}
	wg.Wait()
}

func shardScriptRun(arg string) (string, error) {
	shardScriptMu.Lock()
	if out, ok := shardScriptOut[arg]; ok {
		shardScriptMu.Unlock()
		return out, nil
	}
	mu := shardScriptArg[arg]
	if mu == nil {
		mu = new(sync.Mutex)
		shardScriptArg[arg] = mu
	}
	shardScriptMu.Unlock()

	mu.Lock()
	defer mu.Unlock()
	shardScriptMu.Lock()
	out, ok := shardScriptOut[arg]
	shardScriptMu.Unlock()
	if ok {
		return out, nil
	}
	cmd := exec.Command("bash", shardScript, arg)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	b, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %v\n%s", shardScript, arg, err, stderr.String())
	}
	shardScriptMu.Lock()
	shardScriptOut[arg] = string(b)
	shardScriptMu.Unlock()
	return string(b), nil
}

func lines(t *testing.T, s string) []string {
	t.Helper()
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}
