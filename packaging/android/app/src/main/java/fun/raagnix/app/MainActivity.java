package fun.raagnix.app;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.graphics.Color;
import android.media.AudioAttributes;
import android.media.MediaPlayer;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.webkit.JavascriptInterface;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public class MainActivity extends Activity {
    private WebView webView;
    private MediaPlayer mediaPlayer;
    private final ExecutorService executor = Executors.newCachedThreadPool();
    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private volatile boolean isPrepared = false;
    private volatile int currentPlayToken = 0;

    private final Runnable progressRunnable = new Runnable() {
        @Override
        public void run() {
            if (mediaPlayer != null && isPrepared) {
                try {
                    boolean playing = mediaPlayer.isPlaying();
                    double pos = mediaPlayer.getCurrentPosition() / 1000.0;
                    double dur = Math.max(0, mediaPlayer.getDuration() / 1000.0);
                    evalJS("window.__onPlayerProgress && window.__onPlayerProgress(" + pos + "," + dur + "," + playing + ");");
                } catch (Exception ignored) {
                }
            }
            mainHandler.postDelayed(this, 500);
        }
    };

    @SuppressLint("SetJavaScriptEnabled")
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        webView = new WebView(this);
        webView.setBackgroundColor(Color.parseColor("#0c0907"));

        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setMediaPlaybackRequiresUserGesture(false);
        settings.setAllowFileAccess(true);
        settings.setUseWideViewPort(true);
        settings.setLoadWithOverviewMode(true);
        settings.setMixedContentMode(WebSettings.MIXED_CONTENT_ALWAYS_ALLOW);

        webView.setWebViewClient(new WebViewClient());
        webView.setWebChromeClient(new WebChromeClient());
        webView.addJavascriptInterface(new RaagnixBridge(), "RaagnixBridge");
        webView.loadUrl("file:///android_asset/www/index.html");

        setContentView(webView);
        mainHandler.postDelayed(progressRunnable, 500);
    }

    private void evalJS(final String js) {
        mainHandler.post(() -> {
            if (webView != null) {
                webView.evaluateJavascript(js, null);
            }
        });
    }

    private void releasePlayer() {
        isPrepared = false;
        if (mediaPlayer != null) {
            try {
                mediaPlayer.reset();
                mediaPlayer.release();
            } catch (Exception ignored) {
            }
            mediaPlayer = null;
        }
    }

    @Override
    public void onBackPressed() {
        if (webView != null) {
            webView.evaluateJavascript("window.__handleAndroidBack ? window.__handleAndroidBack() : false", value -> {
                if (!"true".equals(value)) {
                    if (webView.canGoBack()) {
                        webView.goBack();
                    } else {
                        super.onBackPressed();
                    }
                }
            });
        } else {
            super.onBackPressed();
        }
    }

    @Override
    protected void onDestroy() {
        mainHandler.removeCallbacks(progressRunnable);
        releasePlayer();
        executor.shutdownNow();
        super.onDestroy();
    }

    public class RaagnixBridge {
        @JavascriptInterface
        public void innerTube(final String reqId, final String endpoint, final String payloadJson, final String clientKind) {
            executor.execute(() -> {
                try {
                    String resp = postInnerTube(endpoint, payloadJson, clientKind);
                    String escaped = JSONObject.quote(resp);
                    evalJS("window.__onBridgeResult && window.__onBridgeResult(" + JSONObject.quote(reqId) + ", true, " + escaped + ");");
                } catch (Exception e) {
                    String err = JSONObject.quote(e.getMessage() != null ? e.getMessage() : e.toString());
                    evalJS("window.__onBridgeResult && window.__onBridgeResult(" + JSONObject.quote(reqId) + ", false, " + err + ");");
                }
            });
        }

        @JavascriptInterface
        public void httpGet(final String reqId, final String urlStr) {
            executor.execute(() -> {
                HttpURLConnection conn = null;
                try {
                    URL url = new URL(urlStr);
                    conn = (HttpURLConnection) url.openConnection();
                    conn.setRequestMethod("GET");
                    conn.setConnectTimeout(15000);
                    conn.setReadTimeout(15000);
                    conn.setRequestProperty("User-Agent", "Raagnix/1.2.0 (Android)");
                    int code = conn.getResponseCode();
                    InputStream is = code >= 400 ? conn.getErrorStream() : conn.getInputStream();
                    String body = readAll(is);
                    if (code >= 400) {
                        throw new Exception("HTTP " + code);
                    }
                    evalJS("window.__onBridgeResult && window.__onBridgeResult(" + JSONObject.quote(reqId) + ", true, " + JSONObject.quote(body) + ");");
                } catch (Exception e) {
                    String err = JSONObject.quote(e.getMessage() != null ? e.getMessage() : e.toString());
                    evalJS("window.__onBridgeResult && window.__onBridgeResult(" + JSONObject.quote(reqId) + ", false, " + err + ");");
                } finally {
                    if (conn != null) conn.disconnect();
                }
            });
        }

        @JavascriptInterface
        public void playVideo(final String videoId) {
            final int token = ++currentPlayToken;
            executor.execute(() -> {
                try {
                    String streamUrl = resolveAudioStream(videoId);
                    if (token != currentPlayToken) return;
                    if (streamUrl == null || streamUrl.isEmpty()) {
                        evalJS("window.__onPlayerError && window.__onPlayerError('No playable audio stream found');");
                        return;
                    }
                    mainHandler.post(() -> {
                        if (token != currentPlayToken) return;
                        startMediaPlayer(streamUrl, token);
                    });
                } catch (Exception e) {
                    if (token != currentPlayToken) return;
                    String msg = e.getMessage() != null ? e.getMessage() : "Playback error";
                    evalJS("window.__onPlayerError && window.__onPlayerError(" + JSONObject.quote(msg) + ");");
                }
            });
        }

        @JavascriptInterface
        public void pause() {
            mainHandler.post(() -> {
                if (mediaPlayer != null && isPrepared && mediaPlayer.isPlaying()) {
                    mediaPlayer.pause();
                    evalJS("window.__onPlayerState && window.__onPlayerState(false);");
                }
            });
        }

        @JavascriptInterface
        public void resume() {
            mainHandler.post(() -> {
                if (mediaPlayer != null && isPrepared && !mediaPlayer.isPlaying()) {
                    mediaPlayer.start();
                    evalJS("window.__onPlayerState && window.__onPlayerState(true);");
                }
            });
        }

        @JavascriptInterface
        public void seekTo(final int seconds) {
            mainHandler.post(() -> {
                if (mediaPlayer != null && isPrepared) {
                    mediaPlayer.seekTo(Math.max(0, seconds * 1000));
                }
            });
        }

        @JavascriptInterface
        public void setVolume(final float vol) {
            mainHandler.post(() -> {
                if (mediaPlayer != null) {
                    float v = Math.max(0f, Math.min(1f, vol));
                    mediaPlayer.setVolume(v, v);
                }
            });
        }
    }

    private void startMediaPlayer(final String streamUrl, final int token) {
        releasePlayer();
        try {
            mediaPlayer = new MediaPlayer();
            mediaPlayer.setAudioAttributes(new AudioAttributes.Builder()
                    .setUsage(AudioAttributes.USAGE_MEDIA)
                    .setContentType(AudioAttributes.CONTENT_TYPE_MUSIC)
                    .build());
            Map<String, String> headers = new HashMap<>();
            headers.put("User-Agent", "com.google.android.apps.youtube.music/7.21.50 (Linux; U; Android 14) gzip");
            mediaPlayer.setDataSource(this, android.net.Uri.parse(streamUrl), headers);
            mediaPlayer.setOnPreparedListener(mp -> {
                if (token != currentPlayToken) return;
                isPrepared = true;
                mp.start();
                double dur = Math.max(0, mp.getDuration() / 1000.0);
                evalJS("window.__onPlayerReady && window.__onPlayerReady(" + dur + ");");
            });
            mediaPlayer.setOnCompletionListener(mp -> {
                if (token != currentPlayToken) return;
                evalJS("window.__onPlayerEnded && window.__onPlayerEnded();");
            });
            mediaPlayer.setOnErrorListener((mp, what, extra) -> {
                if (token != currentPlayToken) return true;
                evalJS("window.__onPlayerError && window.__onPlayerError('MediaPlayer error " + what + "/" + extra + "');");
                return true;
            });
            mediaPlayer.prepareAsync();
        } catch (Exception e) {
            evalJS("window.__onPlayerError && window.__onPlayerError(" + JSONObject.quote(e.getMessage() != null ? e.getMessage() : "Audio init failed") + ");");
        }
    }

    private String resolveAudioStream(String videoId) throws Exception {
        String[] clients = {"ANDROID_MUSIC", "VISIONOS"};
        for (String clientKind : clients) {
            try {
                JSONObject req = new JSONObject();
                req.put("videoId", videoId);
                req.put("contentCheckOk", true);
                req.put("racyCheckOk", true);
                String raw = postInnerTube("player", req.toString(), clientKind);
                JSONObject root = new JSONObject(raw);
                JSONObject streaming = root.optJSONObject("streamingData");
                if (streaming == null) continue;
                String best = pickBestAudioUrl(streaming.optJSONArray("adaptiveFormats"));
                if (best != null) return best;
                best = pickBestAudioUrl(streaming.optJSONArray("formats"));
                if (best != null) return best;
            } catch (Exception ignored) {
            }
        }
        return null;
    }

    private String pickBestAudioUrl(JSONArray formats) {
        if (formats == null) return null;
        String bestMp4 = null;
        int bestMp4Bitrate = -1;
        String bestAny = null;
        int bestAnyBitrate = -1;
        for (int i = 0; i < formats.length(); i++) {
            JSONObject f = formats.optJSONObject(i);
            if (f == null) continue;
            String url = f.optString("url", "");
            if (url.isEmpty()) continue;
            String mime = f.optString("mimeType", "");
            if (!mime.startsWith("audio/")) continue;
            int bitrate = f.optInt("bitrate", 0);
            if (mime.contains("mp4") && bitrate > bestMp4Bitrate) {
                bestMp4Bitrate = bitrate;
                bestMp4 = url;
            }
            if (bitrate > bestAnyBitrate) {
                bestAnyBitrate = bitrate;
                bestAny = url;
            }
        }
        return bestMp4 != null ? bestMp4 : bestAny;
    }

    private String postInnerTube(String endpoint, String payloadJson, String clientKind) throws Exception {
        String clientName = "WEB_REMIX";
        String clientId = "67";
        String clientVersion = "1.20250219.01.00";
        String userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36";

        if ("ANDROID_MUSIC".equals(clientKind)) {
            clientName = "ANDROID_MUSIC";
            clientId = "21";
            clientVersion = "7.21.50";
            userAgent = "com.google.android.apps.youtube.music/7.21.50 (Linux; U; Android 14) gzip";
        } else if ("VISIONOS".equals(clientKind)) {
            clientName = "VISIONOS";
            clientId = "101";
            clientVersion = "1.02";
        }

        JSONObject body = new JSONObject(payloadJson != null && !payloadJson.isEmpty() ? payloadJson : "{}");
        JSONObject client = new JSONObject();
        client.put("clientName", clientName);
        client.put("clientVersion", clientVersion);
        client.put("hl", "en");
        client.put("gl", "IN");
        if ("ANDROID_MUSIC".equals(clientKind)) {
            client.put("osName", "Android");
            client.put("osVersion", "14");
            client.put("androidSdkVersion", 34);
        }
        JSONObject ctx = new JSONObject();
        ctx.put("client", client);
        body.put("context", ctx);

        URL url = new URL("https://music.youtube.com/youtubei/v1/" + endpoint + "?prettyPrint=false");
        HttpURLConnection conn = (HttpURLConnection) url.openConnection();
        try {
            conn.setRequestMethod("POST");
            conn.setDoOutput(true);
            conn.setConnectTimeout(15000);
            conn.setReadTimeout(20000);
            conn.setRequestProperty("Content-Type", "application/json");
            conn.setRequestProperty("User-Agent", userAgent);
            conn.setRequestProperty("X-YouTube-Client-Name", clientId);
            conn.setRequestProperty("X-YouTube-Client-Version", clientVersion);
            conn.setRequestProperty("Origin", "https://music.youtube.com");
            conn.setRequestProperty("Referer", "https://music.youtube.com/");

            byte[] out = body.toString().getBytes(StandardCharsets.UTF_8);
            try (OutputStream os = conn.getOutputStream()) {
                os.write(out);
            }
            int code = conn.getResponseCode();
            InputStream is = code >= 400 ? conn.getErrorStream() : conn.getInputStream();
            String resp = readAll(is);
            if (code >= 400) {
                throw new Exception("InnerTube HTTP " + code);
            }
            return resp;
        } finally {
            conn.disconnect();
        }
    }

    private String readAll(InputStream is) throws Exception {
        if (is == null) return "";
        StringBuilder sb = new StringBuilder();
        try (BufferedReader br = new BufferedReader(new InputStreamReader(is, StandardCharsets.UTF_8))) {
            char[] buf = new char[8192];
            int n;
            while ((n = br.read(buf)) != -1) {
                sb.append(buf, 0, n);
            }
        }
        return sb.toString();
    }
}
