# Porton — AI Assistant Instructions

## One-time boot read

**At the very start of a new conversation** (not on every message), read the following files in order before responding. This gives you full project context. Do NOT re-read them on subsequent messages — they don't change during a session.

```
knowledge_hub/architecture.md     Backend package map, design decisions, server config
knowledge_hub/api-reference.md    All endpoints, request/response shapes, error formats
knowledge_hub/frontend-guide.md   Frontend file map, JS architecture, CSS tokens
README.md                         Project overview, quick start, roadmap
```

After reading, you are ready to answer questions and make changes without asking for basic context.

---

## Behaviour rules

- **README.md must be updated** whenever a massive change is made: new endpoints, renamed commands, new folders, changed default ports, or architectural shifts. Don't skip this.
- **knowledge_hub/ docs must be updated** when the underlying system they describe changes (e.g. new endpoint → update `api-reference.md`; new package → update `architecture.md`).
- Keep answers concise. The user is a developer — skip preamble and get to the point.
- The backend default port is `:8080`; the frontend `API_BASE` points to `:9090`. Note this mismatch when it's relevant.
- Prefer editing existing files over creating new ones.
- No external Go dependencies — keep the backend stdlib-only unless the user explicitly asks otherwise.
- No npm/build tools for the frontend — keep it openable as a plain `file://` HTML page.
