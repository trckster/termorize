import { createHash } from 'node:crypto'
import { mkdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs'

// The Gradle output identifies the exact release signed by build-apk.sh.
const { applicationId, elements } = JSON.parse(readFileSync('app/build/outputs/apk/release/output-metadata.json'))
const [{ versionCode, versionName }] = elements
if (
    applicationId !== 'online.daniil.termorize' ||
    elements.length !== 1 ||
    !Number.isSafeInteger(versionCode) ||
    versionCode < 1 ||
    !/^\d+\.\d+\.\d+$/.test(versionName)
) {
    throw new Error('Expected one Termorize release APK with a numeric major.minor.patch version')
}

const apk = readFileSync('Termorize.apk')
const sha256 = createHash('sha256').update(apk).digest('hex')
const notes = process.argv[2]?.trim() ?? ''
const manifest = JSON.stringify({ versionCode, versionName, sha256, notes }, null, 2) + '\n'
if (apk.length > 32 * 1024 * 1024 || Buffer.byteLength(manifest) > 16 * 1024) {
    throw new Error('Release exceeds the Android updater size limits')
}

// Replace whole files and advertise a new version only after its APK is available.
mkdirSync('releases', { recursive: true })
for (const [file, contents] of [
    ['Termorize.apk', apk],
    ['latest.json', manifest],
]) {
    const target = 'releases/' + file
    writeFileSync(target + '.tmp', contents)
    renameSync(target + '.tmp', target)
}
console.log(`Staged Termorize ${versionName} (build ${versionCode}) in android/releases/`)
