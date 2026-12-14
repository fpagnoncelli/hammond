import axios from 'axios'
import i18n from '@src/i18n'

const url = '/api/me/notifications/devices'

// The push manager of the service worker. There is none without HTTPS, nor on
// iPhone and iPad until the app is on the Home Screen.
async function pushManager() {
  const registration = await navigator.serviceWorker?.getRegistration()
  return (window.Notification && registration?.pushManager) || null
}

// 'unsupported', 'blocked', 'on' or 'off' on this device.
export async function pushState() {
  const manager = await pushManager()
  if (!manager) return 'unsupported'
  if (Notification.permission === 'denied') return 'blocked'
  return (await manager.getSubscription()) ? 'on' : 'off'
}

// Asks for the permission, so it must follow a click.
export async function turnPushOn(serverKey) {
  if ((await Notification.requestPermission()) !== 'granted') return
  const manager = await pushManager()
  const subscription = (await manager.getSubscription()) || (await subscribe(manager, serverKey))
  await send(await withKey(manager, subscription, serverKey))
}

export async function turnPushOff() {
  const subscription = await (await pushManager())?.getSubscription()
  if (!subscription) return
  await subscription.unsubscribe()
  // The server finds out by itself at the next notification, if this fails.
  await axios.delete(url, { data: { endpoint: subscription.endpoint } }).catch(() => {})
}

// Run when the app starts and at login: the device gets the notifications of
// its current user, also after the server was moved or restored.
export async function syncPush() {
  try {
    const manager = await pushManager()
    const subscription = await manager?.getSubscription()
    if (!subscription) return
    const { data } = await axios.get('/api/me/notifications')
    await send(await withKey(manager, subscription, data.pushKey))
  } catch (err) {
    console.log(err)
  }
}

const subscribe = (manager, serverKey) =>
  manager.subscribe({ userVisibleOnly: true, applicationServerKey: serverKey })

const send = (subscription) => axios.post(url, { ...subscription.toJSON(), language: i18n.global.locale.value })

// A subscription only works with the key it was made with.
async function withKey(manager, subscription, serverKey) {
  if (toBase64(subscription.options.applicationServerKey) === serverKey) return subscription
  await subscription.unsubscribe()
  return subscribe(manager, serverKey)
}

function toBase64(buffer) {
  return btoa(String.fromCharCode(...new Uint8Array(buffer)))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '')
}
