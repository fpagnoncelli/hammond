// The file shared to the app, kept by the service worker; it is given out once.
export async function takeSharedFile() {
  if (!("caches" in window)) return null;
  const cache = await caches.open("hammond-share");
  const response = await cache.match("/shared-file");
  if (!response) return null;
  await cache.delete("/shared-file");
  const blob = await response.blob();
  const name = decodeURIComponent(
    response.headers.get("X-File-Name") || "shared",
  );
  return new File([blob], name, { type: blob.type });
}
