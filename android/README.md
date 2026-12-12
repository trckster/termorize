# Termorize for Android

The APK bundles the Vue interface and runs it in Android System WebView. It connects to the existing Termorize API at `https://termorize.daniil.online/api`. It needs an internet connection. Signing in with Telegram uses the same account as the website and bot. Guest accounts expire after seven days.

## Install on your phone

1. Copy `Termorize.apk` to the phone and open it from Files. Use Android 8.0 or later with an up-to-date Android System WebView.
2. If Android asks, allow Files to install apps from this source, then tap **Install**. You can turn that permission off afterwards.
3. Open Termorize and choose **Continue via Telegram** or **Try without registration**.

To open shared words and collections in the app, select the Termorize domain under **Settings → Apps → Termorize → Open by default** if your phone offers that option. The personal signing key is not registered with the website, so Android may open those links in a browser by default.

## Build a signed APK

Use Linux with JDK 17 or 21, Node.js 24.22.1 or later, pnpm 12.15.0, OpenSSL and an Android SDK. Set `ANDROID_HOME` to the SDK root, install Android platform 36 and Build Tools 35.0.0 and 36.0.0, and put the JDK tools on `PATH`.

From the repository root, run

```sh
(cd frontend && pnpm install --frozen-lockfile)
./android/build-apk.sh "Check for updates in Settings and install signed releases directly from Termorize."
```

The script compiles the Android frontend, builds a release APK, signs it, verifies its signature and alignment, and prints its SHA-256 digest. The output is `android/Termorize.apk`. With a connected device and USB debugging enabled, you can also install it with `adb install -r android/Termorize.apk`.

The optional argument supplies the release notes shown on the phone. The script stages a copy of the signed APK and its version, notes and checksum in `android/releases/`.

The first build creates a private signing key and password in `${XDG_DATA_HOME:-$HOME/.local/share}/termorize/android/`. Back up that directory securely. Keep both files out of source control. Android requires the same signing key and application ID to update an existing installation.

## Updates on the phone

If you installed 1.0.0, open the signed 1.1.0 APK once and choose **Update**. Keep the existing installation to preserve its session.

Starting with 1.1.0, Termorize checks on launch. You can also use **Settings → App updates → Check for updates** inside the installed Android app. Choose **Later** to skip the prompt or **Update now** to continue. If prompted, allow Termorize to install apps from this source, then return to the app. Termorize checks the SHA-256 digest, application ID, version and signing certificate before opening the Android installer. Confirm the update there.

## Publish a release

The frontend Nginx server serves two public HTTPS routes without login. `GET /api/android/latest` returns the release metadata and `GET /api/android/download` downloads the signed APK. Route these paths to the frontend if you have a separate reverse proxy for the API.

1. On the server, create `android/releases/` under the Compose project or set `ANDROID_RELEASE_DIR` to an existing persistent directory. The frontend mounts this directory read-only. Make sure Nginx can read the files.
2. Deploy the changed Compose file and rebuild the frontend once with `docker compose up -d --build --no-deps frontend` on an existing installation. The endpoints return 404 until you publish the files.
3. For each new version, increase `versionCode` and update `versionName` in `android/app/build.gradle`. Run the build command above on the signing machine with the new release notes. Keep the key and password on that machine.
4. From the repository root, replace the example destination below with the server directory from step 1. Upload the APK first so the new metadata only appears once the download is ready. Run the final check from the same checkout.

```sh
dest=user@server:/path/to/termorize/android/releases/
rsync --checksum android/releases/Termorize.apk "$dest" &&
  rsync --checksum android/releases/latest.json "$dest" &&
  node android/check-release.mjs
```

The check compares both live responses with the locally staged release. Subsequent releases only require replacing the two files. CI signs with a temporary test key and never publishes an APK.

## Checks

Run `cd android && ./gradlew :app:lintRelease` for Android lint. The Android build fails if it includes the Admin page or its API module. A regular web build retains the Admin routes.

For a device smoke test, check Telegram authorization, guest translation, saving and editing a pair, vocabulary, collections, practice, history, statistics and settings. Rotate during a translation and use Back with a dialog open. Restart offline and use **Retry** after reconnecting to verify session recovery.
