(settleDelayMS, timeoutMS) => new Promise(resolve => {
    let quietTimer;
    let maxTimer;
    const finish = stable => {
        observer.disconnect();
        clearTimeout(quietTimer);
        clearTimeout(maxTimer);
        resolve(stable);
    };
    const resetQuietTimer = () => {
        clearTimeout(quietTimer);
        quietTimer = setTimeout(() => finish(true), settleDelayMS);
    };
    const observer = new MutationObserver(resetQuietTimer);
    observer.observe(document.documentElement, {
        childList: true,
        subtree: true,
        attributes: true,
        characterData: true,
    });

    // 硬上限独立于静默计时器，不能被页面变化重置。
    maxTimer = setTimeout(() => finish(false), timeoutMS);
    resetQuietTimer();
})
