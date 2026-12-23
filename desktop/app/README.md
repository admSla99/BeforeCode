# BeforeCode Desktop app on Electron

This app replaces the Wails app in `desktop/` (ADR 0052). It is not released yet; `desktop/README.md` describes what the Desktop app does.

```
cd desktop/app
npm ci
npm run dev                         # the window reloads when the code changes
npm run check                       # TypeScript
npm test                            # vitest
npm run build && npm run test:e2e   # starts the built app
```
