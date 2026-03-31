# Porton — Frontend Guide

## Stack

- Vanilla JavaScript (ES2020, no transpilation)
- Plain HTML5 + CSS3
- No build tools, no npm, no CDN dependencies
- Works via `file://` protocol — Tauri-compatible

---

## File Map

```
frontend/
├── index.html   Semantic HTML shell. Imports style.css + app.js.
├── style.css    All styles. CSS custom properties for future theming.
└── app.js       All logic. fetch() calls, DOM rendering, event wiring.
```

---

## index.html Structure

```
<header>          Title "Dev Port Manager" + Refresh button
<main>
  <section>       Running Apps — #app-list div, populated by JS
  <section>       Start New App — form with name + command inputs
<div#toast>       Flash notifications (success/error)
```

---

## app.js Architecture

The file has four logical sections (no module system needed):

### 1. Config
```js
const API_BASE = 'http://localhost:9090';
```
**This is the only thing to change when the backend port changes.**

### 2. API layer — thin fetch wrappers
| Function | Method | Endpoint | Returns |
|----------|--------|----------|---------|
| `fetchApps()` | GET | `/apps` | `App[]` |
| `startApp(name, command)` | POST | `/run` | `App` |
| `stopApp(name)` | POST | `/stop` | `{message}` |

All three functions throw an `Error` with the backend's `error` string on failure — callers use try/catch.

### 3. UI helpers
| Function | Purpose |
|----------|---------|
| `renderApps(apps)` | Replaces `#app-list` content with a `<table>` or empty-state message |
| `showToast(msg, isError)` | Flashes a notification; auto-dismisses after 3 s |
| `setLoading(btn, bool)` | Disables Start button + changes text during in-flight request |
| `formatUptime(isoString)` | Converts `start_time` → `"2m 14s"` string |
| `escapeHtml(str)` | XSS-safe string interpolation into innerHTML |

### 4. Event wiring (runs on `DOMContentLoaded`)
- **Refresh button** → `loadAndRender()`
- **Start form submit** → `startApp()` → refresh → clear form
- **Table click (delegated)** → reads `data-action` attribute (`stop` or `copy`)
  - `stop` → `stopApp()` → refresh
  - `copy` → `navigator.clipboard.writeText(data-url)`

Event delegation is used on `#app-list` so listeners survive full re-renders.

---

## CSS Design Tokens (style.css)

All colours are CSS custom properties on `:root`. Override them in a Tauri `<style>` injection to change the theme without touching `style.css`.

| Token | Default | Role |
|-------|---------|------|
| `--color-bg` | `#13151a` | Page background |
| `--color-surface` | `#1e2029` | Cards, header |
| `--color-border` | `#2c2f3a` | Borders, dividers |
| `--color-text` | `#dde1ec` | Primary text |
| `--color-text-muted` | `#6b7185` | Labels, table headers |
| `--color-accent` | `#5c9cf5` | Primary buttons, port badge |
| `--color-danger` | `#e05c5c` | Stop button, error toast |
| `--color-success` | `#4caf82` | Success toast, status dot |

---

## Extending the Frontend

- **New endpoint** → add a fetch wrapper in the API layer, call it from an event handler
- **New column** → add `<th>` in `renderApps`, add `<td>` in the row template
- **New section** → add a `<section class="card">` in `index.html`, wire it in `app.js`
- **Theme** → override CSS variables in the Tauri webview or a second stylesheet
