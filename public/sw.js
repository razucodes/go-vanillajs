// Bump the version to drop everything cached by older versions
const CACHE_NAME = "moviehub-v3";

self.addEventListener("install", () => {
  self.skipWaiting();
});

// Remove caches from older versions and take control of open pages
self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys()
      .then((names) => Promise.all(
        names.filter((name) => name !== CACHE_NAME).map((name) => caches.delete(name))
      ))
      .then(() => self.clients.claim())
  );
});

// Network first: always show the latest version when online, and keep a copy
// so the app still works offline.
self.addEventListener("fetch", (event) => {
  const request = event.request;
  // Only GET requests can be cached; leave everything else to the network
  if (request.method !== "GET" || !request.url.startsWith("http")) return;
  // Never cache requests that carry a login token (favorites, watchlist)
  if (request.headers.has("Authorization")) return;

  // For our own files, ask the server for the current version instead of
  // trusting the browser's HTTP cache (which may hold copies from before the
  // server sent no-cache headers)
  const sameOrigin = new URL(request.url).origin === self.location.origin;
  const networkRequest = sameOrigin
    ? fetch(request.url, { cache: "no-cache", credentials: "same-origin" })
    : fetch(request);

  event.respondWith(
    networkRequest
      .then((response) => {
        if (response.ok || response.type === "opaque") {
          const copy = response.clone();
          caches.open(CACHE_NAME).then((cache) => cache.put(request, copy));
        }
        return response;
      })
      .catch(() => caches.match(request).then((cached) => cached || Response.error()))
  );
});
