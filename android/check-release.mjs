import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { readFileSync } from 'node:fs'

const origin = process.argv[2] ?? 'https://termorize.daniil.online'
const staged = JSON.parse(readFileSync(new URL('./releases/latest.json', import.meta.url)))

async function get(endpoint, type) {
    const url = new URL('/api/android/' + endpoint, origin)
    const response = await fetch(url, { redirect: 'error', signal: AbortSignal.timeout(30000) })
    assert.equal(response.status, 200, `${url} returned HTTP ${response.status}`)
    assert.equal(response.headers.get('content-type')?.split(';')[0], type)
    assert.match(response.headers.get('cache-control') ?? '', /no-store/)
    return response
}

const latest = await get('latest', 'application/json')
assert.deepEqual(await latest.json(), staged, 'Server metadata differs from the staged release')
const download = await get('download', 'application/vnd.android.package-archive')
assert.equal(download.headers.get('content-disposition'), 'attachment; filename="Termorize.apk"')
const digest = createHash('sha256')
for await (const chunk of download.body) digest.update(chunk)
assert.equal(digest.digest('hex'), staged.sha256, 'Downloaded APK differs from the staged release')
console.log(`Verified Termorize ${staged.versionName} (build ${staged.versionCode}) at ${origin}`)
