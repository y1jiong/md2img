(async () => {
    // 模板显式注册的任务；自定义 HTML 也可以提供 __md2imgReady Promise。
    await Promise.all([
        window.__md2imgMathJaxReady,
        window.__md2imgMermaidReady,
        window.__md2imgReady,
        window.MathJax?.startup?.promise,
    ]);
    // 排版可能触发新的字体加载，因此在排版任务之后等待。
    if (document.fonts) {
        await document.fonts.ready;
    }
})()
