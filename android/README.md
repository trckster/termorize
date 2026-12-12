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
./android/build-apk.sh
```

The script compiles the Android frontend, builds a release APK, signs it, verifies its signature and alignment, and prints its SHA-256 digest. The output is `android/Termorize.apk`. With a connected device and USB debugging enabled, you can also install it with `adb install -r android/Termorize.apk`.

## Updates

The first build creates a private signing key and password in `${XDG_DATA_HOME:-$HOME/.local/share}/termorize/android/`. Back up that directory securely. Keep both files out of source control. Android requires the same signing key and application ID to update an existing installation.

Increase `versionCode` and update `versionName` in `app/build.gradle` for the next release. Rebuild and install the new APK over the previous one. The installed UI changes when you install a new APK. API and account data stay on the existing server.

## Checks

Run `cd android && ./gradlew :app:lintRelease` for Android lint. The Android build fails if it includes the Admin page or its API module. A regular web build retains the Admin routes.

For a device smoke test, check Telegram authorization, guest translation, saving and editing a pair, vocabulary, collections, practice, history, statistics and settings. Rotate during a translation and use Back with a dialog open. Restart offline and use **Retry** after reconnecting to verify session recovery.
