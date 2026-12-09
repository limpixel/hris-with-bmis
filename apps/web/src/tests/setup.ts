// Node 24 exposes an undefined `localStorage` global, so Vitest skips copying
// jsdom's Storage onto globalThis. Put it back for tests that exercise the session.
const jsdomWindow = (globalThis as { jsdom?: { window: Window } }).jsdom?.window
if (jsdomWindow) {
  Object.defineProperty(globalThis, 'localStorage', {
    value: jsdomWindow.localStorage,
    configurable: true,
  })
}
