package browser

import (
	"context"
	"fmt"
	"log"
	"md2img/util"
	"os"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

const (
	fileUrlPrefix = "file://"

	contextTimeout = 30 * time.Second
)

var (
	browserCtx      context.Context
	browserCancel   context.CancelFunc
	allocatorCancel context.CancelFunc

	initBrowser = sync.OnceFunc(func() {
		// 创建无头Chrome实例
		options := []chromedp.ExecAllocatorOption{
			chromedp.Flag("headless", "new"),          // 启用全新无头模式
			chromedp.Flag("disable-gpu", true),        // 避免 GPU 渲染问题
			chromedp.Flag("no-sandbox", true),         // 有些系统必须禁用 sandbox
			chromedp.Flag("enable-automation", false), // 禁用自动化提示
		}
		var allocatorCtx context.Context
		allocatorCtx, allocatorCancel = chromedp.NewExecAllocator(
			context.Background(),
			append(chromedp.DefaultExecAllocatorOptions[:], options...)...,
		)
		browserCtx, browserCancel = chromedp.NewContext(allocatorCtx)
	})
)

func Shutdown() {
	if browserCancel != nil {
		browserCancel()
	}
	if allocatorCancel != nil {
		allocatorCancel()
	}
}

func HTML(html []byte, width int64, mobile bool, wait time.Duration) ([]byte, error) {
	// 创建临时HTML文件
	tempFile, err := os.CreateTemp("", "render-*.html")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tempFile.Name())

	if _, err := tempFile.Write(html); err != nil {
		return nil, err
	}
	tempFile.Close()

	// 渲染为图片
	return URL(fileUrlPrefix+tempFile.Name(), width, mobile, wait)
}

func URL(url string, width int64, mobile bool, wait time.Duration) ([]byte, error) {
	initBrowser()

	tabCtx, tabCancel := chromedp.NewContext(browserCtx)
	defer tabCancel()

	// 创建带超时的上下文
	ctx, cancel := context.WithTimeout(tabCtx, contextTimeout)
	defer cancel()

	// 运行Chrome任务
	if err := chromedp.Do(ctx,
		setDeviceMetrics(width, mobile),
		chromedp.Navigate(url),
		chromedp.WaitReady("body"),
		chromedp.Poll[chromedp.Void](`document.readyState === 'complete'`),
	); err != nil {
		return nil, fmt.Errorf("浏览器渲染失败: %w", err)
	}

	// 用户指定的额外等待放在最终检查前，避免等待期间启动的排版尚未完成。
	util.Sleep(ctx, wait)
	if err := chromedp.Do(ctx, waitForRenderReady()); err != nil {
		return nil, fmt.Errorf("等待页面排版完成失败: %w", err)
	}

	// 所有来源（包括 file://）均进行尽力而为的稳定检查。
	stable, err := chromedp.Run(ctx, waitForDOMStable(150*time.Millisecond, time.Second))
	if err != nil {
		return nil, fmt.Errorf("DOM稳定性检查失败: %w", err)
	}
	if !stable {
		log.Println("DOM稳定性检查达到等待上限，按当前页面截图")
	}

	// 执行截图任务
	buf, err := chromedp.Run(ctx, chromedp.FullScreenshot(100))
	if err != nil {
		return nil, fmt.Errorf("截图失败: %w", err)
	}

	return buf, nil
}

// setDeviceMetrics 设置页面视口宽高、缩放比例以及是否模拟移动端设备。
func setDeviceMetrics(width int64, mobile bool) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		_, err := cdp.Call(ctx, t, emulation.SetDeviceMetricsOverride,
			emulation.SetDeviceMetricsOverrideParams{
				Width:             width,
				Height:            0,
				DeviceScaleFactor: 2,
				Mobile:            mobile,
			})
		return err
	})
}
