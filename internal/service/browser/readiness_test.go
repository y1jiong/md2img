package browser

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// JS 等待逻辑使用 Node 内置测试运行器及虚拟时钟，不依赖 CDN 或本机 Chrome。
func TestReadinessJavaScript(t *testing.T) {
	node := os.Getenv("NODE_BINARY")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("需要 Node.js 运行 JS 回归测试，可用 NODE_BINARY 指定路径")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, node, "--test", "testdata/readiness.test.cjs").CombinedOutput()
	if err != nil {
		t.Fatalf("JS readiness tests: %v\n%s", err, output)
	}
	t.Logf("%s", output)
}

func TestWaitForDOMStableInvalidDurations(t *testing.T) {
	for _, durations := range [][2]time.Duration{
		{0, time.Second},
		{-time.Millisecond, time.Second},
		{time.Millisecond, 0},
		{time.Microsecond, time.Second},
	} {
		_, err := waitForDOMStable(durations[0], durations[1])(context.Background(), nil)
		if err == nil {
			t.Errorf("waitForDOMStable(%s, %s) should fail", durations[0], durations[1])
		}
	}
}
