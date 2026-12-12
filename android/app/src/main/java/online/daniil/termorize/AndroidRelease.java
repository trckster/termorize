package online.daniil.termorize;

import android.content.Context;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.Signature;
import android.os.Build;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.file.Files;
import java.nio.file.StandardCopyOption;
import java.security.DigestOutputStream;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.Arrays;

final class AndroidRelease {
    // Neither the WebView nor the release metadata may supply a download URL.
    private static final String BASE = "https://termorize.daniil.online/api/android/";
    private static final int MAX_APK_BYTES = 32 * 1024 * 1024;
    final int code;
    final String name;
    final String notes;
    private final String sha256;

    AndroidRelease(JSONObject json) throws JSONException {
        code = json.getInt("versionCode");
        name = json.getString("versionName");
        notes = json.optString("notes", "");
        sha256 = json.getString("sha256");
        if (code < 1 || !name.matches("[0-9]+(\\.[0-9]+){2}") || !sha256.matches("[0-9a-f]{64}")) {
            throw new JSONException("Invalid Android release");
        }
    }

    static AndroidRelease latest() throws IOException, JSONException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        fetch("latest", bytes, 16 * 1024);
        return new AndroidRelease(new JSONObject(bytes.toString("UTF-8")));
    }

    private static void fetch(String endpoint, OutputStream output, int limit) throws IOException {
        HttpURLConnection connection = (HttpURLConnection) new URL(BASE + endpoint).openConnection();
        connection.setInstanceFollowRedirects(false);
        connection.setUseCaches(false);
        connection.setConnectTimeout(8000);
        connection.setReadTimeout(15000);
        try {
            if (connection.getResponseCode() != HttpURLConnection.HTTP_OK) {
                throw new IOException("Release unavailable");
            }
            try (InputStream input = connection.getInputStream()) {
                byte[] buffer = new byte[16384];
                int count;
                while ((count = input.read(buffer)) != -1) {
                    limit -= count;
                    if (limit < 0 || Thread.currentThread().isInterrupted()) throw new IOException("Download aborted");
                    output.write(buffer, 0, count);
                }
            }
        } finally {
            connection.disconnect();
        }
    }

    File download(Context context) throws IOException, NoSuchAlgorithmException, PackageManager.NameNotFoundException {
        File directory = new File(context.getCacheDir(), "updates");
        Files.createDirectories(directory.toPath());
        // Never expose partial bytes at the URI previously granted to the installer.
        File apk = File.createTempFile("download-", ".apk", context.getCacheDir());
        try {
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            try (OutputStream output = new DigestOutputStream(Files.newOutputStream(apk.toPath()), digest)) {
                fetch("download", output, MAX_APK_BYTES);
            }
            StringBuilder hex = new StringBuilder();
            for (byte b : digest.digest()) hex.append(String.format("%02x", b));
            if (!sha256.contentEquals(hex)) throw new SecurityException("APK checksum mismatch");
            verifyPackage(context, apk);
            File target = new File(directory, "Termorize.apk");
            Files.move(apk.toPath(), target.toPath(), StandardCopyOption.ATOMIC_MOVE);
            return target;
        } finally {
            Files.deleteIfExists(apk.toPath());
        }
    }

    @SuppressWarnings("deprecation")
    private void verifyPackage(Context context, File apk) throws PackageManager.NameNotFoundException {
        PackageManager manager = context.getPackageManager();
        int flags = Build.VERSION.SDK_INT >= 28 ? PackageManager.GET_SIGNING_CERTIFICATES : PackageManager.GET_SIGNATURES;
        PackageInfo installed = manager.getPackageInfo(context.getPackageName(), flags);
        PackageInfo candidate = manager.getPackageArchiveInfo(apk.getPath(), flags);
        if (candidate == null || !installed.packageName.equals(candidate.packageName)
                || code <= BuildConfig.VERSION_CODE || !name.equals(candidate.versionName)
                || code != (Build.VERSION.SDK_INT >= 28 ? candidate.getLongVersionCode() : candidate.versionCode)) {
            throw new SecurityException("Unexpected APK identity or version");
        }
        Signature[] expected = signers(installed);
        if (expected == null || expected.length == 0 || !Arrays.equals(expected, signers(candidate))) {
            throw new SecurityException("Unexpected APK signer");
        }
    }

    @SuppressWarnings("deprecation")
    private static Signature[] signers(PackageInfo info) {
        if (Build.VERSION.SDK_INT < 28) return info.signatures;
        return info.signingInfo == null ? null : info.signingInfo.getApkContentsSigners();
    }
}
