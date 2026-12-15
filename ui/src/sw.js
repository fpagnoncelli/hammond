// Service worker: when the server cannot be reached, the app and the last data
// seen come from the cache. The build fills in __FILES__ and __VERSION__.
/* global __FILES__ */
const appCache = "hammond-app-__VERSION__";
const dataCache = "hammond-data";
const shareCache = "hammond-share";
const dataPaths = /^\/api\/(me|masters|settings|system\/status|vehicles)(\/|$)/;

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches
      .open(appCache)
      .then((cache) => cache.addAll(__FILES__))
      .then(() => self.skipWaiting()),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((names) =>
        Promise.all(
          names
            .filter((n) => ![appCache, dataCache, shareCache].includes(n))
            .map((n) => caches.delete(n)),
        ),
      )
      .then(() => self.clients.claim()),
  );
});

self.addEventListener("fetch", (event) => {
  const { request } = event;
  const { origin, pathname, search } = new URL(request.url);
  if (
    request.method === "POST" &&
    pathname === "/share-target" &&
    origin === location.origin
  ) {
    event.respondWith(receiveShare(request));
    return;
  }
  if (request.method !== "GET" || origin !== location.origin) return;

  if (dataPaths.test(pathname) && !search) {
    event.respondWith(serverFirst(event, request, true));
  } else if (pathname.startsWith("/assets/")) {
    event.respondWith(
      caches.match(request).then((cached) => cached || fetch(request)),
    );
  } else if (request.mode === "navigate" && !pathname.startsWith("/api/")) {
    event.respondWith(serverFirst(event, "/", false));
  }
});

async function serverFirst(event, key, save) {
  const cached = await caches.match(key, { ignoreVary: true });
  if (!cached) return fetchAndSave(event, key, save);

  // With something to show, don't wait long for a bad connection.
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 5000);
  try {
    const response = await fetchAndSave(event, key, save, controller.signal);
    return response.status < 502 ? response : cached;
  } catch (e) {
    return cached;
  } finally {
    clearTimeout(timer);
  }
}

async function fetchAndSave(event, key, save, signal) {
  const response = await fetch(event.request, { signal });
  if (save && response.ok) {
    const copy = response.clone();
    const headers = new Headers(copy.headers);
    // Tells the app that the server did not answer.
    headers.set("x-offline", "1");
    event.waitUntil(
      copy
        .blob()
        .then(async (body) =>
          (await caches.open(dataCache)).put(
            key,
            new Response(body, { headers }),
          ),
        ),
    );
  }
  return response;
}

self.addEventListener("push", (event) => {
  const { title, body } = event.data.json();
  event.waitUntil(
    self.registration.showNotification(title, { body, icon: "/icon-192.png" }),
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  event.waitUntil(
    self.clients
      .matchAll({ type: "window", includeUncontrolled: true })
      .then(([open]) => (open ? open.focus() : self.clients.openWindow("/"))),
  );
});

// A photo shared to the installed app waits here until the home page takes it.
async function receiveShare(request) {
  const form = await request.formData();
  const file = form.getAll("file").find((value) => value instanceof File);
  if (file) {
    const headers = {
      "Content-Type": file.type,
      "X-File-Name": encodeURIComponent(file.name),
    };
    await (
      await caches.open(shareCache)
    ).put("/shared-file", new Response(file, { headers }));
  }
  return Response.redirect("/?shared=1", 303);
}
