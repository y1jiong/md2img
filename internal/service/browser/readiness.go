package browser

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

var (
	//go:embed dom_stable.js
	domStableJS string
	//go:embed render_ready.js
	renderReadyJS string
)

// waitForRenderReady 等待模板提供的排版任务及字体，失败或父 context 超时均返回错误。
func waitForRenderReady() chromedp.Action[chromedp.Void] {
	return chromedp.Evaluate[chromedp.Void](renderReadyJS, chromedp.EvalAwaitPromise)
}

// waitForDOMStable 返回 true 表示观察到静默窗口，false 表示达到 JS 等待上限。
// Go 超时仅作为脚本卡住时的保险，不能当作页面稳定而吞掉。
func waitForDOMStable(settleDelay, timeout time.Duration) chromedp.Action[bool] {
	return func(ctx context.Context, t *chromedp.Target) (bool, error) {
		if settleDelay < time.Millisecond || timeout < time.Millisecond {
			return false, fmt.Errorf("DOM等待时间必须至少为1ms")
		}
		ctx, cancel := context.WithTimeout(ctx, timeout+500*time.Millisecond)
		defer cancel()

		return chromedp.Evaluate[bool](
			fmt.Sprintf("(%s)(%d, %d)", domStableJS, settleDelay.Milliseconds(), timeout.Milliseconds()),
			chromedp.EvalAwaitPromise,
		)(ctx, t)
	}
}
