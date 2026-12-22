package fun.raagnix.app;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.Context;
import android.graphics.Color;
import android.media.AudioManager;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.webkit.JavascriptInterface;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import androidx.annotation.OptIn;
import androidx.media3.common.AudioAttributes;
import androidx.media3.common.C;
import androidx.media3.common.MediaItem;
import androidx.media3.common.PlaybackException;
import androidx.media3.common.Player;
import androidx.media3.common.util.UnstableApi;
import androidx.media3.datasource.DefaultHttpDataSource;
import androidx.media3.exoplayer.ExoPlayer;
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public class MainActivity extends Activity {
    private static final String BROWSER_UA =
            "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36";

    private WebView webView;
    private ExoPlayer exoPlayer;
    private final ExecutorService executor = Executors.newCachedThreadPool();
    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private volatile int currentPlayToken = 0;
    private volatile String cachedVisitorData = "";

    private final Runnable progressRunnable = new Runnable() {
        @Override
        public void run() {
            if (exoPlayer != null) {
                try {
                    boolean playing = exoPlayer.isPlaying();
                    double pos = Math.max(0, exoPlayer.getCurrentPosition() / 1000.0);
                    long rawDur = exoPlayer.getDuration();
                    double dur = rawDur > 0 && rawDur != C.TIME_UNSET ? rawDur / 1000.0 : 0;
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
        webView.setFitsSystemWindows(true);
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
        if (exoPlayer != null) {
            try {
                exoPlayer.release();
            } catch (Exception ignored) {
            }
            exoPlayer = null;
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
                    String resp = postInnerTube("https://music.youtube.com/youtubei/v1/", endpoint, payloadJson, clientKind, "");
                    evalJS("window.__onBridgeResult && window.__onBridgeResult(" + JSONObject.quote(reqId) + ", true, " + JSONObject.quote(resp) + ");");
                } catch (Exception e) {
                    String err = e.getMessage() != null ? e.getMessage() : e.toString();
                    evalJS("window.__onBridgeResult && window.__onBridgeResult(" + JSONObject.quote(reqId) + ", false, " + JSONObject.quote(err) + ");");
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
                    conn.setRequestProperty("User-Agent", "Raagnix/1.2.4 (Android)");
                    int code = conn.getResponseCode();
                    InputStream is = code >= 400 ? conn.getErrorStream() : conn.getInputStream();
                    String body = readAll(is);
                    if (code >= 400) {
                        throw new Exception("HTTP " + code);
                    }
                    evalJS("window.__onBridgeResult && window.__onBridgeResult(" + JSONObject.quote(reqId) + ", true, " + JSONObject.quote(body) + ");");
                } catch (Exception e) {
                    String err = e.getMessage() != null ? e.getMessage() : e.toString();
                    evalJS("window.__onBridgeResult && window.__onBridgeResult(" + JSONObject.quote(reqId) + ", false, " + JSONObject.quote(err) + ");");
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
                        evalJS("window.__onPlayerError && window.__onPlayerError('Could not resolve playable audio stream');");
                        return;
                    }
                    mainHandler.post(() -> {
                        if (token != currentPlayToken) return;
                        startExoPlayer(streamUrl, token);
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
                if (exoPlayer != null) {
                    exoPlayer.pause();
                    evalJS("window.__onPlayerState && window.__onPlayerState(false);");
                }
            });
        }

        @JavascriptInterface
        public void resume() {
            mainHandler.post(() -> {
                if (exoPlayer != null) {
                    exoPlayer.play();
                    evalJS("window.__onPlayerState && window.__onPlayerState(true);");
                }
            });
        }

        @JavascriptInterface
        public void seekTo(final int seconds) {
            mainHandler.post(() -> {
                if (exoPlayer != null) {
                    exoPlayer.seekTo(Math.max(0L, seconds * 1000L));
                }
            });
        }

        @JavascriptInterface
        public void setVolume(final float vol) {
            mainHandler.post(() -> {
                if (exoPlayer != null) {
                    exoPlayer.setVolume(Math.max(0f, Math.min(1f, vol)));
                }
            });
        }
    }

    @OptIn(markerClass = UnstableApi.class)
    private void startExoPlayer(final String streamUrl, final int token) {
        releasePlayer();
        try {
            AudioManager am = (AudioManager) getSystemService(Context.AUDIO_SERVICE);
            if (am != null) {
                am.requestAudioFocus(null, AudioManager.STREAM_MUSIC, AudioManager.AUDIOFOCUS_GAIN);
            }
            DefaultHttpDataSource.Factory httpFactory = new DefaultHttpDataSource.Factory()
                    .setUserAgent(BROWSER_UA)
                    .setAllowCrossProtocolRedirects(true)
                    .setConnectTimeoutMs(15000)
                    .setReadTimeoutMs(20000);

            exoPlayer = new ExoPlayer.Builder(this)
                    .setMediaSourceFactory(new DefaultMediaSourceFactory(httpFactory))
                    .build();

            AudioAttributes attrs = new AudioAttributes.Builder()
                    .setUsage(C.USAGE_MEDIA)
                    .setContentType(C.AUDIO_CONTENT_MUSIC)
                    .build();
            exoPlayer.setAudioAttributes(attrs, true);
            exoPlayer.setWakeMode(C.WAKE_MODE_NETWORK);

            exoPlayer.addListener(new Player.Listener() {
                @Override
                public void onPlaybackStateChanged(int state) {
                    if (token != currentPlayToken) return;
                    if (state == Player.STATE_READY) {
                        long rawDur = exoPlayer.getDuration();
                        double dur = rawDur > 0 && rawDur != C.TIME_UNSET ? rawDur / 1000.0 : 0;
                        evalJS("window.__onPlayerReady && window.__onPlayerReady(" + dur + ");");
                    } else if (state == Player.STATE_ENDED) {
                        evalJS("window.__onPlayerEnded && window.__onPlayerEnded();");
                    }
                }

                @Override
                public void onPlayerError(PlaybackException error) {
                    if (token != currentPlayToken) return;
                    String msg = error.getMessage() != null ? error.getMessage() : "ExoPlayer error";
                    evalJS("window.__onPlayerError && window.__onPlayerError(" + JSONObject.quote(msg) + ");");
                }
            });

            exoPlayer.setMediaItem(MediaItem.fromUri(streamUrl));
            exoPlayer.prepare();
            exoPlayer.play();
        } catch (Exception e) {
            evalJS("window.__onPlayerError && window.__onPlayerError(" + JSONObject.quote(e.getMessage() != null ? e.getMessage() : "Audio init failed") + ");");
        }
    }

    private String ensureVisitorData() {
        if (!cachedVisitorData.isEmpty()) return cachedVisitorData;
        try {
            String raw = postInnerTube("https://music.youtube.com/youtubei/v1/", "visitor_id", "{}", "WEB_REMIX", "");
            JSONObject obj = new JSONObject(raw);
            JSONObject rc = obj.optJSONObject("responseContext");
            if (rc != null) {
                String vd = rc.optString("visitorData", "");
                if (!vd.isEmpty()) {
                    cachedVisitorData = vd;
                }
            }
        } catch (Exception ignored) {
        }
        return cachedVisitorData;
    }

    private String resolveAudioStream(String videoId) {
        String visitorData = ensureVisitorData();
        String[] bases = {
                "https://www.youtube.com/youtubei/v1/",
                "https://music.youtube.com/youtubei/v1/"
        };
        String[] clients = {"VISIONOS", "ANDROID_VR", "ANDROID_MUSIC"};
        for (String base : bases) {
            for (String clientKind : clients) {
                try {
                    JSONObject req = new JSONObject();
                    req.put("videoId", videoId);
                    req.put("contentCheckOk", true);
                    req.put("racyCheckOk", true);
                    String raw = postInnerTube(base, "player", req.toString(), clientKind, visitorData);
                    JSONObject root = new JSONObject(raw);
                    JSONObject ps = root.optJSONObject("playabilityStatus");
                    if (ps != null && !"OK".equals(ps.optString("status"))) {
                        continue;
                    }
                    JSONObject streaming = root.optJSONObject("streamingData");
                    if (streaming == null) continue;
                    String best = pickBestAudioUrl(streaming.optJSONArray("adaptiveFormats"));
                    if (best != null) return best;
                    best = pickBestAudioUrl(streaming.optJSONArray("formats"));
                    if (best != null) return best;
                } catch (Exception ignored) {
                }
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

    private String postInnerTube(String baseUrl, String endpoint, String payloadJson, String clientKind, String visitorData) throws Exception {
        String clientName = "WEB_REMIX";
        String clientId = "67";
        String clientVersion = "1.20250219.01.00";
        String userAgent = BROWSER_UA;

        if ("VISIONOS".equals(clientKind)) {
            clientName = "VISIONOS";
            clientId = "101";
            clientVersion = "1.02";
        } else if ("ANDROID_VR".equals(clientKind)) {
            clientName = "ANDROID_VR";
            clientId = "109";
            clientVersion = "1.60.19";
            userAgent = "com.google.android.apps.youtube.vr.oculus/1.60.19 (Linux; U; Android 12L; eureka-user Build/SQ3A.220605.009.A1) gzip";
        } else if ("ANDROID_MUSIC".equals(clientKind)) {
            clientName = "ANDROID_MUSIC";
            clientId = "21";
            clientVersion = "7.21.50";
            userAgent = "com.google.android.apps.youtube.music/7.21.50 (Linux; U; Android 14) gzip";
        }

        JSONObject body = new JSONObject(payloadJson != null && !payloadJson.isEmpty() ? payloadJson : "{}");
        JSONObject client = new JSONObject();
        client.put("clientName", clientName);
        client.put("clientVersion", clientVersion);
        client.put("hl", "en");
        client.put("gl", "IN");
        if (visitorData != null && !visitorData.isEmpty()) {
            client.put("visitorData", visitorData);
        }
        if ("ANDROID_MUSIC".equals(clientKind) || "ANDROID_VR".equals(clientKind)) {
            client.put("osName", "Android");
            client.put("osVersion", "14");
            client.put("androidSdkVersion", 34);
        }
        JSONObject ctx = new JSONObject();
        ctx.put("client", client);
        body.put("context", ctx);

        URL url = new URL(baseUrl + endpoint + "?prettyPrint=false");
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
            if (visitorData != null && !visitorData.isEmpty()) {
                conn.setRequestProperty("X-Goog-Visitor-Id", visitorData);
            }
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
