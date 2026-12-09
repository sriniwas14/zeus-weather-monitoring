const CACHE_NAME = 'zeus-map-tiles-v1'
const MAX_ENTRIES = 600
const TILE_HOSTS = new Set([
  'server.arcgisonline.com',
  'basemaps.cartocdn.com',
  'tiles.basemaps.cartocdn.com',
])

self.addEventListener('install', (event) => {
  event.waitUntil(self.skipWaiting())
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((names) =>
        Promise.all(
          names
            .filter((name) => name.startsWith('zeus-map-tiles-') && name !== CACHE_NAME)
            .map((name) => caches.delete(name)),
        ),
      )
      .then(() => self.clients.claim()),
  )
})

async function trimCache(cache) {
  const keys = await cache.keys()
  const excess = keys.length - MAX_ENTRIES
  for (let i = 0; i < excess; i++) {
    await cache.delete(keys[i])
  }
}

function isCacheableResponse(res) {
  return res && (res.ok || res.type === 'opaque')
}

async function cacheFirst(request) {
  const cache = await caches.open(CACHE_NAME)
  const cached = await cache.match(request)
  if (cached) {
    return cached
  }

  const response = await fetch(request)
  if (isCacheableResponse(response)) {
    await cache.put(request, response.clone())
    await trimCache(cache)
  }
  return response
}

async function staleWhileRevalidate(request) {
  const cache = await caches.open(CACHE_NAME)
  const cached = await cache.match(request)

  const networkPromise = fetch(request)
    .then(async (response) => {
      if (isCacheableResponse(response)) {
        await cache.put(request, response.clone())
        await trimCache(cache)
      }
      return response
    })
    .catch(() => cached)

  return cached || networkPromise
}

self.addEventListener('fetch', (event) => {
  const { request } = event
  if (request.method !== 'GET') {
    return
  }

  let url
  try {
    url = new URL(request.url)
  } catch {
    return
  }

  if (!TILE_HOSTS.has(url.hostname)) {
    return
  }

  if (url.pathname.endsWith('/style.json')) {
    event.respondWith(staleWhileRevalidate(request))
    return
  }

  event.respondWith(cacheFirst(request))
})
