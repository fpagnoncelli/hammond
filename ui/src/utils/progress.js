// A thin progress bar at the top of the page while a route loads
// (replaces nprogress, which is no longer maintained).
let bar = null
let timer = null
let width = 0

function element() {
  if (!bar) {
    bar = document.createElement('div')
    bar.id = 'route-progress'
    document.body.appendChild(bar)
  }
  return bar
}

export function start() {
  const el = element()
  clearInterval(timer)
  width = 10
  el.style.opacity = '1'
  el.style.width = `${width}%`
  timer = setInterval(() => {
    width += (90 - width) * 0.1
    el.style.width = `${width}%`
  }, 200)
}

export function done() {
  if (!bar) return
  clearInterval(timer)
  bar.style.width = '100%'
  bar.style.opacity = '0'
  setTimeout(() => {
    if (bar && bar.style.opacity === '0') bar.style.width = '0%'
  }, 300)
}
