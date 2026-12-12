package online.daniil.termorize;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.net.Uri;
import android.provider.Settings;
import android.webkit.WebMessage;
import android.webkit.WebMessagePort;

import androidx.core.content.FileProvider;

import org.json.JSONObject;

import java.io.File;
import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

final class AppUpdater {
    static final int INSTALL_PERMISSION = 100;
    private final Activity activity;
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private WebMessagePort port;
    private AndroidRelease release;
    private String status = "idle";
    private boolean checked;
    private boolean resumed;
    private File pending;

    AppUpdater(Activity activity) {
        this.activity = activity;
    }

    void connect(WebMessagePort channel) {
        port = channel;
        if (channel == null) return;
        if (!checked) check();
        else send(status);
    }

    void handle(String command) {
        if ("dismiss-update".equals(command) && !busy()) {
            release = null;
            send("idle");
        }
        if ("check-update".equals(command)) check();
        if ("install-update".equals(command) && "available".equals(status)) {
            if (activity.getPackageManager().canRequestPackageInstalls()) {
                download();
                return;
            }
            try {
                send("permission");
                Intent settings = new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                        Uri.parse("package:" + activity.getPackageName()));
                activity.startActivityForResult(settings, INSTALL_PERMISSION);
            } catch (ActivityNotFoundException | SecurityException e) {
                send("denied");
            }
        }
    }

    void permissionResult() {
        if (!"permission".equals(status)) return;
        if (activity.getPackageManager().canRequestPackageInstalls()) download();
        else send("denied");
    }

    private boolean busy() {
        return "checking".equals(status) || "downloading".equals(status) || "permission".equals(status);
    }

    private void check() {
        if (busy()) return;
        checked = true;
        release = null;
        send("checking");
        worker.execute(() -> {
            try {
                AndroidRelease next = AndroidRelease.latest();
                activity.runOnUiThread(() -> {
                    if (next.code > BuildConfig.VERSION_CODE) {
                        release = next;
                        send("available");
                    } else {
                        send("current");
                    }
                });
            } catch (Exception e) {
                activity.runOnUiThread(() -> send("unreachable"));
            }
        });
    }

    private void download() {
        AndroidRelease selected = release;
        send("downloading");
        worker.execute(() -> {
            try {
                File apk = selected.download(activity);
                activity.runOnUiThread(() -> {
                    pending = apk;
                    openInstaller();
                });
            } catch (SecurityException e) {
                activity.runOnUiThread(() -> send("invalid"));
            } catch (Exception e) {
                activity.runOnUiThread(() -> send("failed"));
            }
        });
    }

    void setResumed(boolean active) {
        resumed = active;
        if (active) openInstaller();
    }

    private void openInstaller() {
        if (!resumed || pending == null) return;
        File apk = pending;
        pending = null;
        try {
            Uri uri = FileProvider.getUriForFile(activity, activity.getPackageName() + ".updates", apk);
            Intent install = new Intent(Intent.ACTION_VIEW)
                    .setDataAndType(uri, "application/vnd.android.package-archive")
                    .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            activity.startActivity(install);
            send("idle");
        } catch (ActivityNotFoundException | SecurityException | IllegalArgumentException e) {
            send("failed");
        }
    }

    private void send(String state) {
        status = state;
        if (port == null) return;
        Map<String, Object> message = new HashMap<>();
        message.put("status", status);
        message.put("installed", BuildConfig.VERSION_NAME);
        if (release != null) {
            message.put("version", release.name);
            message.put("notes", release.notes);
            message.put("needsPermission", !activity.getPackageManager().canRequestPackageInstalls());
        }
        port.postMessage(new WebMessage(new JSONObject(message).toString()));
    }

    void destroy() {
        port = null;
        worker.shutdownNow();
    }
}
