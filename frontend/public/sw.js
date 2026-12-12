// Leave API requests, login callbacks and the site's version checks alone.
// Only replace failed page navigations. Never store account or vocabulary data.
self.addEventListener('fetch', (event) => {
    const { request } = event
    if (request.mode !== 'navigate' || request.destination !== 'document' || request.method !== 'GET') return
    const url = new URL(request.url)
    if (url.origin !== self.location.origin || url.pathname.startsWith('/api/') || url.pathname.startsWith('/login/'))
        return
    event.respondWith(fetch(request).catch(offlinePage))
})

function offlinePage() {
    const ru = self.navigator.language.startsWith('ru')
    return new Response(
        `<!doctype html>
<html lang="${ru ? 'ru' : 'en'}">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Termorize</title>
<style>
    :root { color-scheme: light dark; font: 16px/1.5 system-ui, sans-serif }
    body { margin: 0; min-height: 100dvh; display: grid; place-items: center }
    main { padding: 1.5rem; max-width: 24rem; text-align: center }
    h1 { font-size: 1.5rem }
    button { font: inherit; background: #216e4a; color: white; border: 0; border-radius: .6rem; padding: .7rem 1.5rem; cursor: pointer }
</style>
<main>
    <h1>Termorize</h1>
    <p>${ru ? 'Не удалось подключиться. Проверьте соединение с интернетом.' : 'Can’t reach Termorize. Check your internet connection and try again.'}</p>
    <button onclick="location.reload()">${ru ? 'Повторить' : 'Retry'}</button>
</main>
</html>`,
        { status: 503, headers: { 'Content-Type': 'text/html; charset=utf-8', 'Cache-Control': 'no-store' } }
    )
}
