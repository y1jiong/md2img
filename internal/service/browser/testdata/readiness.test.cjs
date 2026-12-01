const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const domScript = fs.readFileSync(path.join(__dirname, '../dom_stable.js'), 'utf8');
const readyScript = fs.readFileSync(path.join(__dirname, '../render_ready.js'), 'utf8');
const flush = () => new Promise(setImmediate);

function deferred() {
    let resolve, reject;
    const promise = new Promise((yes, no) => { resolve = yes; reject = no; });
    return { promise, resolve, reject };
}

function domEnvironment() {
    let now = 0, sequence = 0, observer;
    const timers = new Map();
    const document = { documentElement: {} };
    const context = vm.createContext({
        document,
        setTimeout(fn, delay) {
            const id = ++sequence;
            timers.set(id, { at: now + delay, fn });
            return id;
        },
        clearTimeout(id) { timers.delete(id); },
        MutationObserver: class {
            constructor(callback) { this.callback = callback; observer = this; }
            observe(target, options) { this.target = target; this.options = options; this.active = true; }
            disconnect() { this.active = false; }
        },
    });
    return {
        start(quiet = 150, max = 1000) {
            return vm.runInContext(`(${domScript})(${quiet}, ${max})`, context);
        },
        advance(ms) {
            const end = now + ms;
            for (;;) {
                const next = [...timers].sort((a, b) => a[1].at - b[1].at)[0];
                if (!next || next[1].at > end) break;
                now = next[1].at;
                timers.delete(next[0]);
                next[1].fn();
            }
            now = end;
        },
        mutate(type) {
            if (observer.active && observer.options[type]) observer.callback();
        },
        assertClean() {
            assert.equal(timers.size, 0, 'all timers must be cleared');
            assert.equal(observer.active, false, 'observer must disconnect');
        },
        get observer() { return observer; },
        document,
    };
}

test('static page settles after quiet window, not maximum timeout', async () => {
    const env = domEnvironment();
    let result;
    const done = env.start();
    done.then(value => { result = value; });
    assert.equal(env.observer.target, env.document.documentElement);
    assert.equal(env.observer.options.subtree, true);
    env.advance(149);
    await flush();
    assert.equal(result, undefined);
    env.advance(1);
    assert.equal(await done, true);
    env.assertClean();
});

for (const type of ['childList', 'attributes', 'characterData']) {
    test(`${type} changes reset the quiet window`, async () => {
        const env = domEnvironment();
        let result;
        const done = env.start();
        done.then(value => { result = value; });
        env.advance(100);
        env.mutate(type);
        env.advance(100);
        await flush();
        assert.equal(result, undefined);
        env.advance(50);
        assert.equal(await done, true);
        env.assertClean();
    });
}

test('continuous mutations cannot reset maximum timeout', async () => {
    const env = domEnvironment();
    const done = env.start();
    for (let i = 0; i < 9; i++) {
        env.advance(100);
        env.mutate('childList');
    }
    env.advance(100);
    assert.equal(await done, false);
    env.assertClean();
});

test('maximum timeout also bounds a longer quiet window', async () => {
    const env = domEnvironment();
    const done = env.start(2000, 1000);
    env.advance(1000);
    assert.equal(await done, false);
    env.assertClean();
});

test('render readiness waits for all tasks, then fonts', async () => {
    const math = deferred(), mermaid = deferred(), custom = deferred(), fonts = deferred();
    let fontsRequested = false, finished = false;
    const done = vm.runInNewContext(readyScript, {
        window: {
            __md2imgMathJaxReady: math.promise,
            __md2imgMermaidReady: mermaid.promise,
            __md2imgReady: custom.promise,
        },
        document: { fonts: { get ready() { fontsRequested = true; return fonts.promise; } } },
    });
    done.then(() => { finished = true; });
    math.resolve();
    mermaid.resolve();
    await flush();
    assert.equal(fontsRequested, false);
    custom.resolve();
    await flush();
    assert.equal(fontsRequested, true);
    assert.equal(finished, false);
    fonts.resolve();
    await done;
    assert.equal(finished, true);
});

test('plain HTML needs no library globals', async () => {
    await vm.runInNewContext(readyScript, { window: {}, document: {} });
});

test('custom MathJax template startup promise is awaited', async () => {
    const startup = deferred();
    let finished = false;
    const done = vm.runInNewContext(readyScript, {
        window: { MathJax: { startup: { promise: startup.promise } } }, document: {},
    });
    done.then(() => { finished = true; });
    await flush();
    assert.equal(finished, false);
    startup.resolve();
    await done;
});

test('render rejection is propagated instead of treated as stable', async () => {
    await assert.rejects(vm.runInNewContext(readyScript, {
        window: { __md2imgReady: Promise.reject(new Error('render failed')) }, document: {},
    }), /render failed/);
});

function loadTemplate(name, window, document, loadLibrary = () => {}) {
    const html = fs.readFileSync(path.join(__dirname, '../../markdown', name + '.html'), 'utf8');
    const context = vm.createContext({ window, document });
    for (const [, attributes, body] of html.matchAll(/<script\b([^>]*)>([\s\S]*?)<\/script>/g)) {
        if (/\bsrc=/.test(attributes)) loadLibrary(window);
        else vm.runInContext(body, context);
    }
}

test('MathJax template exposes the actual startup completion', async () => {
    const startup = deferred();
    const window = {};
    loadTemplate('mathjax', window, {}, () => { window.MathJax.startup = { promise: startup.promise }; });
    let finished = false;
    window.__md2imgMathJaxReady.then(() => { finished = true; });
    await flush();
    assert.equal(finished, false);
    startup.resolve();
    await window.__md2imgMathJaxReady;
    assert.equal(finished, true);
});

test('Mermaid is run once after DOMContentLoaded and its promise is awaited', async () => {
    const render = deferred();
    let onReady, runs = 0;
    const document = {
        readyState: 'loading',
        addEventListener(event, callback, options) {
            assert.equal(event, 'DOMContentLoaded');
            assert.equal(options.once, true);
            onReady = callback;
        },
    };
    const window = { mermaid: {
        initialize(options) { assert.equal(options.startOnLoad, false); },
        run(options) {
            assert.equal(options.querySelector, '.mermaid');
            runs++;
            return render.promise;
        },
    } };
    loadTemplate('mermaid', window, document);
    assert.equal(runs, 0);
    onReady();
    await flush();
    assert.equal(runs, 1);
    let finished = false;
    window.__md2imgMermaidReady.then(() => { finished = true; });
    await flush();
    assert.equal(finished, false);
    render.resolve();
    await window.__md2imgMermaidReady;
    assert.equal(finished, true);
});

for (const [name, ready] of [
    ['mathjax', '__md2imgMathJaxReady'],
    ['mermaid', '__md2imgMermaidReady'],
]) {
    test(`${name} loading failure is visible to the browser`, async () => {
        const window = {};
        loadTemplate(name, window, {});
        await assert.rejects(window[ready], /failed to load/);
    });
}
