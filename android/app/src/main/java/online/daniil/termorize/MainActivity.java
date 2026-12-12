package online.daniil.termorize;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.webkit.CookieManager;
import android.webkit.WebChromeClient;
import android.webkit.WebMessage;
import android.webkit.WebMessagePort;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.Toast;
import android.window.OnBackInvokedDispatcher;

import java.io.IOException;

public final class MainActivity extends Activity {
    private static final String HOST = "termorize.daniil.online";
    private static final String HOME = "https://" + HOST + "/";
    private WebView web;
    private FrameLayout root;
    private WebMessagePort appPort;
    private final AppUpdater updater = new AppUpdater(this);

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        root = new FrameLayout(this);
        web = new WebView(this);
        root.addView(web);
        if (Build.VERSION.SDK_INT >= 30) {
            getWindow().setDecorFitsSystemWindows(false);
            getWindow().setNavigationBarContrastEnforced(true);
            root.setOnApplyWindowInsetsListener((view, insets) -> {
                android.graphics.Insets safe = insets.getInsets(WindowInsets.Type.systemBars()
                        | WindowInsets.Type.displayCutout() | WindowInsets.Type.ime());
                view.setPadding(safe.left, safe.top, safe.right, safe.bottom);
                return WindowInsets.CONSUMED;
            });
        }
        setContentView(root);
        setBarColor(getColor(R.color.background));

        web.getSettings().setJavaScriptEnabled(true);
        web.getSettings().setDomStorageEnabled(true);
        web.getSettings().setAllowFileAccess(false);
        web.getSettings().setAllowContentAccess(false);
        web.setWebChromeClient(new WebChromeClient());
        web.setWebViewClient(new Client());
        if (Build.VERSION.SDK_INT >= 33) {
            getOnBackInvokedDispatcher().registerOnBackInvokedCallback(
                    OnBackInvokedDispatcher.PRIORITY_DEFAULT, this::navigateBack);
        }

        String link = sharedLink(getIntent());
        web.loadUrl(link == null ? HOME : link);
    }

    private static boolean httpsHost(Uri uri, String host) {
        return "https".equals(uri.getScheme()) && host.equals(uri.getEncodedAuthority());
    }

    private static String sharedLink(Intent intent) {
        Uri uri = intent.getData();
        if (!Intent.ACTION_VIEW.equals(intent.getAction()) || uri == null || !httpsHost(uri, HOST)) return null;
        String path = uri.getPath();
        if (path == null || !path.matches("/(words|collections(/join)?)/[\\p{L}\\p{Nd}_-]+")) return null;
        return Uri.parse(HOME).buildUpon().path(path).build().toString();
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        String link = sharedLink(intent);
        if (link != null) {
            setIntent(intent);
            web.loadUrl(link);
        }
    }

    private final class Client extends WebViewClient {
        @Override
        public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
            Uri uri = request.getUrl();
            if (httpsHost(uri, HOST) || httpsHost(uri, "oauth.telegram.org")) return false;
            if (request.isForMainFrame() && ("https".equals(uri.getScheme()) || "tg".equals(uri.getScheme()))) {
                try {
                    startActivity(new Intent(Intent.ACTION_VIEW, uri).addCategory(Intent.CATEGORY_BROWSABLE));
                } catch (ActivityNotFoundException e) {
                    Toast.makeText(MainActivity.this, "No app can open this link", Toast.LENGTH_SHORT).show();
                }
            }
            return true;
        }

        // Keep the real HTTPS origin for HttpOnly cookies, OAuth callbacks and share links.
        // Only API requests go to the server. Routes and UI assets always come from this APK.
        @Override
        public WebResourceResponse shouldInterceptRequest(WebView view, WebResourceRequest request) {
            Uri uri = request.getUrl();
            if (!httpsHost(uri, HOST)) return null;
            String path = uri.getEncodedPath();
            if (path != null && path.startsWith("/api/") && !request.isForMainFrame()) return null;

            if (request.isForMainFrame()) return asset("index.html", "text/html");
            if ("/favicon.svg".equals(path)) return asset("favicon.svg", "image/svg+xml");
            if (path != null && path.matches("/assets/[a-zA-Z0-9_.-]+\\.(js|css)")) {
                return asset(path.substring(1), path.endsWith(".js") ? "text/javascript" : "text/css");
            }
            return missing();
        }

        private WebResourceResponse asset(String name, String type) {
            try {
                return new WebResourceResponse(type, "UTF-8", getAssets().open(name));
            } catch (IOException e) {
                return missing();
            }
        }

        private WebResourceResponse missing() {
            return new WebResourceResponse("text/plain", "UTF-8", 404, "Not Found", null, null);
        }

        @Override
        public void doUpdateVisitedHistory(WebView view, String url, boolean isReload) {
            // Login and logout use pushState/replaceState. Persist cookie changes even if the
            // process is killed before Android can pause the Activity.
            if (url.startsWith(HOME)) CookieManager.getInstance().flush();
        }

        @Override
        public void onPageStarted(WebView view, String url, Bitmap favicon) {
            if (appPort != null) {
                updater.connect(null);
                appPort.close();
                appPort = null;
            }
        }

        @Override
        public void onPageFinished(WebView view, String url) {
            // A pushState navigation can also finish a page, but keeps the same document.
            if (appPort != null || !url.startsWith(HOME)) return;
            WebMessagePort[] ports = view.createWebMessageChannel();
            appPort = ports[0];
            appPort.setWebMessageCallback(new WebMessagePort.WebMessageCallback() {
                @Override
                public void onMessage(WebMessagePort port, WebMessage message) {
                    if (port != appPort) return;
                    String data = message.getData();
                    if (data != null && data.matches("#[0-9a-f]{6}")) setBarColor(Color.parseColor(data));
                    else updater.handle(data);
                }
            });
            view.postWebMessage(new WebMessage("termorize", new WebMessagePort[]{ports[1]}), Uri.parse(HOME));
            updater.connect(appPort);

            // Back must never replay a completed Telegram authorization.
            if (url.startsWith(HOME + "login/telegram/callback")) view.clearHistory();
        }
    }

    private void setBarColor(int color) {
        root.setBackgroundColor(color);
        boolean light = Color.luminance(color) > 0.5;
        if (Build.VERSION.SDK_INT < 35) {
            getWindow().setStatusBarColor(color);
            getWindow().setNavigationBarColor(color);
        }
        if (Build.VERSION.SDK_INT >= 30) {
            int flags = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                    | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
            getWindow().getInsetsController().setSystemBarsAppearance(light ? flags : 0, flags);
        } else {
            int flags = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR | View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
            root.setSystemUiVisibility(light ? flags : 0);
        }
    }

    // Only the pre-33 fallback. Newer devices use the dispatcher registered in onCreate.
    @SuppressLint("GestureBackNavigation")
    @Override
    public void onBackPressed() {
        navigateBack();
    }

    private void navigateBack() {
        web.evaluateJavascript("window.dispatchEvent(new Event('android-back', {cancelable:true}))", result -> {
            if (isDestroyed() || "false".equals(result)) return;
            if (web.canGoBack()) web.goBack();
            else finish();
        });
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == AppUpdater.INSTALL_PERMISSION) updater.permissionResult();
    }

    @Override
    protected void onPause() {
        updater.setResumed(false);
        super.onPause();
        web.onPause();
        CookieManager.getInstance().flush();
    }

    @Override
    protected void onResume() {
        super.onResume();
        web.onResume();
        updater.setResumed(true);
    }

    @Override
    protected void onDestroy() {
        updater.destroy();
        if (appPort != null) appPort.close();
        root.removeView(web);
        web.destroy();
        super.onDestroy();
    }
}
