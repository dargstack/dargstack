package docker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeSwarmDocker logs every call to DARGSTACK_TEST_LOG_FILE.
// `service ps <job>` prints the env var DARGSTACK_TEST_PS_<job>, with "-" in the job name replaced by "_".
func fakeSwarmDocker(t *testing.T, logPath string) *Executor {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "docker")
	const body = `#!/bin/sh
echo "$*" >> "$DARGSTACK_TEST_LOG_FILE"
if [ "$1" = "service" ] && [ "$2" = "create" ]; then
	echo "svcid"
elif [ "$1" = "service" ] && [ "$2" = "ps" ]; then
	[ -n "$DARGSTACK_TEST_PS_HANG" ] && exec sleep 30
	var="DARGSTACK_TEST_PS_$(echo "$3" | tr '-' '_')"
	eval "printf '%s' \"\$$var\""
fi
exit 0
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DARGSTACK_TEST_LOG_FILE", logPath)
	pullPollInterval = time.Millisecond
	t.Cleanup(func() {
		dockerCallTimeout = time.Minute
		pullPollInterval = 2 * time.Second
		pullNoTaskGrace = 15 * time.Second
	})
	return &Executor{binary: script}
}

func TestPullOnNodesRejectedTaskFails(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "log")
	exec := fakeSwarmDocker(t, logPath)
	t.Setenv("DARGSTACK_TEST_PS_stk_pull_0", "node1\tComplete 3 seconds ago\t\nnode2\tRejected 2 seconds ago\tNo such image: x")

	targets := []PullTarget{{Image: "x", Constraints: []string{"node.role==worker"}, Services: []string{"a", "b"}}}
	failures, err := PullOnNodes(context.Background(), exec, "stk", targets, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 1 || !strings.Contains(failures[0], "node2") || !strings.Contains(failures[0], "No such image: x") {
		t.Fatalf("failures = %v", failures)
	}

	b, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	log := string(b)
	for _, want := range []string{"--mode global-job", "--with-registry-auth", "--entrypoint true", "--constraint node.role==worker", "service rm stk_pull-0"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
}

func TestPullOnNodesFailedTaskCountsAsPulled(t *testing.T) {
	exec := fakeSwarmDocker(t, filepath.Join(t.TempDir(), "log"))
	t.Setenv("DARGSTACK_TEST_PS_stk_pull_0", "node1\tFailed 1 second ago\tstarting container failed")

	failures, err := PullOnNodes(context.Background(), exec, "stk", []PullTarget{{Image: "x", Services: []string{"a"}}}, time.Second)
	if err != nil || len(failures) != 0 {
		t.Fatalf("failures = %v, err = %v", failures, err)
	}
}

func TestPullOnNodesSkipsResolvingDigests(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "log")
	exec := fakeSwarmDocker(t, logPath)
	t.Setenv("DARGSTACK_TEST_PS_stk_pull_0", "node1\tComplete 1 second ago\t")
	t.Setenv("DARGSTACK_TEST_PS_stk_pull_1", "node1\tComplete 1 second ago\t")

	targets := []PullTarget{
		{Image: "x:1@sha256:abc", Services: []string{"a"}},
		{Image: "y:1", Services: []string{"b"}},
	}
	if failures, err := PullOnNodes(context.Background(), exec, "stk", targets, time.Second); err != nil || len(failures) != 0 {
		t.Fatalf("failures = %v, err = %v", failures, err)
	}

	b, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	var creates int
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "service create") {
			continue
		}
		creates++
		if strings.HasSuffix(line, "x:1@sha256:abc") != strings.Contains(line, "--no-resolve-image") {
			t.Errorf("--no-resolve-image must be set exactly for the digest-pinned image: %s", line)
		}
	}
	if creates != 2 {
		t.Errorf("created %d jobs, want 2:\n%s", creates, b)
	}
	if !strings.Contains(string(b), "service rm stk_pull-0\n") || !strings.Contains(string(b), "service rm stk_pull-1\n") {
		t.Errorf("jobs not removed:\n%s", b)
	}
}

func TestPullOnNodesIgnoresRetries(t *testing.T) {
	exec := fakeSwarmDocker(t, filepath.Join(t.TempDir(), "log"))
	// node1 retries its failed task, node2 still prepares its first one, so only node1 is done.
	t.Setenv("DARGSTACK_TEST_PS_stk_pull_0", "node1\tStarting 1 second ago\t\nnode1\tFailed 5 seconds ago\tstarting container failed\nnode1\tFailed 9 seconds ago\tstarting container failed\nnode2\tPreparing 9 seconds ago\t")

	failures, err := PullOnNodes(context.Background(), exec, "stk", []PullTarget{{Image: "x", Services: []string{"a"}}}, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 1 || !strings.Contains(failures[0], "timed out") || !strings.Contains(failures[0], "node2") || strings.Contains(failures[0], "node1") {
		t.Fatalf("failures = %v, want only node2 to time out", failures)
	}

	t.Setenv("DARGSTACK_TEST_PS_stk_pull_0", "node1\tStarting 1 second ago\t\nnode1\tFailed 5 seconds ago\tstarting container failed")
	if failures, err := PullOnNodes(context.Background(), exec, "stk", []PullTarget{{Image: "x", Services: []string{"a"}}}, time.Second); err != nil || len(failures) != 0 {
		t.Fatalf("a retrying node whose first task got past the pull must count as pulled: failures = %v, err = %v", failures, err)
	}
}

func TestPullOnNodesNoTasksFails(t *testing.T) {
	exec := fakeSwarmDocker(t, filepath.Join(t.TempDir(), "log"))
	pullNoTaskGrace = 0

	failures, err := PullOnNodes(context.Background(), exec, "stk", []PullTarget{{Image: "x", Services: []string{"a"}}}, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 1 || !strings.Contains(failures[0], "no node satisfies") {
		t.Fatalf("failures = %v", failures)
	}
}

func TestPullJobNameTruncatesStack(t *testing.T) {
	if got := pullJobName(strings.Repeat("s", 80), 12); len(got) != maxServiceNameLen || !strings.HasSuffix(got, "_pull-12") {
		t.Errorf("name = %q", got)
	}
}

func TestPullOnNodesRemovesDoneJobEarly(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "log")
	exec := fakeSwarmDocker(t, logPath)
	t.Setenv("DARGSTACK_TEST_PS_stk_pull_0", "node1\tComplete 1 second ago\t")
	t.Setenv("DARGSTACK_TEST_PS_stk_pull_1", "node1\tPreparing 1 second ago\t")

	targets := []PullTarget{{Image: "x", Services: []string{"a"}}, {Image: "y", Services: []string{"b"}}}
	if _, err := PullOnNodes(context.Background(), exec, "stk", targets, 50*time.Millisecond); err != nil {
		t.Fatal(err)
	}

	b, _ := os.ReadFile(logPath)
	log := string(b)
	if !strings.Contains(log, "service rm stk_pull-0\n") || !strings.Contains(log, "service rm stk_pull-1\n") {
		t.Fatalf("jobs not removed one by one:\n%s", log)
	}
	if strings.Count(log, "service ps stk_pull-0") != 1 {
		t.Errorf("done job polled again after removal:\n%s", log)
	}
}

func TestPullOnNodesHungDockerTimesOut(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "log")
	exec := fakeSwarmDocker(t, logPath)
	t.Setenv("DARGSTACK_TEST_PS_HANG", "1")
	dockerCallTimeout = 200 * time.Millisecond

	start := time.Now()
	_, err := PullOnNodes(context.Background(), exec, "stk", []PullTarget{{Image: "x", Services: []string{"a"}}}, time.Minute)
	if err == nil || !strings.Contains(err.Error(), "did not finish within") {
		t.Fatalf("err = %v, want timeout error", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("took %s", time.Since(start))
	}
	if b, _ := os.ReadFile(logPath); !strings.Contains(string(b), "service rm stk_pull-0") {
		t.Errorf("job not removed:\n%s", b)
	}
}

func TestPullOnNodesInterruptRemovesJobs(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "log")
	exec := fakeSwarmDocker(t, logPath)
	t.Setenv("DARGSTACK_TEST_PS_stk_pull_0", "node1\tPreparing 1 second ago\t")
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)

	_, err := PullOnNodes(ctx, exec, "stk", []PullTarget{{Image: "x", Services: []string{"a"}}}, time.Minute)
	if err == nil || !strings.Contains(err.Error(), "interrupted") {
		t.Fatalf("err = %v, want interrupt error", err)
	}
	if b, _ := os.ReadFile(logPath); !strings.Contains(string(b), "service rm stk_pull-0") {
		t.Errorf("job not removed:\n%s", b)
	}
}
