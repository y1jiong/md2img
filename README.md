## md2img

Markdown to Image.

### Docker Image

[y1jiong/md2img](https://hub.docker.com/r/y1jiong/md2img)

### Usage

```text
POST /markdown?width=0&mobile=false&html=false&wait=1s
POST /html?width=0&mobile=false&wait=1s
POST /url?width=0&mobile=false&wait=1s
```

Post `markdown` / `html` / `url` to get image.

### Rendering readiness

`wait` is an optional extra delay (default `0s`). After this delay, the renderer waits for
Markdown's MathJax/Mermaid tasks and document fonts, then checks DOM stability for all
input types, including local HTML. The DOM check finishes after 150ms without node,
attribute, or text changes, or after a fixed 1s maximum. Reaching that maximum logs a
message and captures the current page; rendering errors and context timeouts fail the request.
All waits remain subject to the overall 30s rendering timeout.

DOM stability is best-effort: it cannot predict future timers, network requests, CSS
animations, or canvas updates. Custom HTML/templates can publish a Promise during page
initialization to signal when their own asynchronous work finishes:

```html
<script>
  window.__md2imgReady = renderMyContent(); // renderMyContent() returns a Promise
  window.__md2imgReady.catch(() => {}); // renderer still observes the original rejection
</script>
```

The bundled MathJax/Mermaid snippets register their completion automatically. Custom
replacements should preserve that behavior or provide `window.__md2imgReady`.

Run regression tests with `go test ./...`. JavaScript timer/template tests additionally
require Node.js on PATH, or `NODE_BINARY=/path/to/node go test ./...`; they are skipped
when Node.js is unavailable.

### Custom template.html

You can customize the template by modifying the [template.html](internal/service/markdown/template.html) file in the
repository. You can change the styles, fonts, and other elements to suit your needs. Finally, place template.html in the
same directory as the binary file.
