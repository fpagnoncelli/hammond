// When a page's code fails to load (e.g. after an upgrade the browser asks for
// old file names), the timeout view reloads the page once. This remembers that
// reload, so a page that keeps failing shows the timeout message instead of
// reloading forever.
const KEY = 'hammond.chunkReloadAt'
const WINDOW_MS = 30 * 1000

function storage() {
  try {
    return window.sessionStorage
  } catch (e) {
    return null
  }
}

// Whether a reload is still allowed (none happened in the last 30 seconds).
export function canReload(now = Date.now()) {
  const last = Number(storage()?.getItem(KEY))
  return !(last && now - last >= 0 && now - last < WINDOW_MS)
}

export function markReload(now = Date.now()) {
  storage()?.setItem(KEY, String(now))
}

// Called once a page's code has loaded.
export function clearReload() {
  storage()?.removeItem(KEY)
}
