package fun.raagnix.app;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Color;
import android.graphics.drawable.Icon;
import android.media.MediaMetadata;
import android.media.audiofx.Equalizer;
import android.media.session.MediaSession;
import android.media.session.PlaybackState;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.webkit.JavascriptInterface;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import androidx.media3.common.AudioAttributes;
import androidx.media3.common.C;
import androidx.media3.common.MediaItem;
import androidx.media3.common.PlaybackException;
import androidx.media3.common.Player;
import androidx.media3.datasource.DefaultHttpDataSource;
import androidx.media3.exoplayer.ExoPlayer;
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileOutputStream;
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
    private static final String BROWSER_UA =
            "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36";
    private static final String VISIONOS_UA =
            "Mozilla/5.0 (Macintosh; Intel Mac OS X 15_7_3) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Safari/605.1.15";
    private static final String IOS_UA =
            "com.google.ios.youtube/20.10.4 (iPhone16,2; U; CPU iOS 18_3_2 like Mac OS X;)";
    private static final String ANDROID_VR_UA =
            "com.google.android.apps.youtube.vr.oculus/1.60.19 (Linux; U; Android 12L; eureka-user Build/SQ3A.220605.009.A1) gzip";
    private static final String ANDROID_MUSIC_UA =
            "com.google.android.apps.youtube.music/7.21.50 (Linux; U; Android 14) gzip";

    private static final class ResolvedStream {
        final String url;
        final String userAgent;
        final boolean isWeb;
        final int attemptIndex;

        ResolvedStream(String url, String userAgent, boolean isWeb, int attemptIndex) {
            this.url = url;
            this.userAgent = userAgent;
            this.isWeb = isWeb;
            this.attemptIndex = attemptIndex;
        }
    }

    private static final String CHANNEL_ID = "raagnix_playback";
    private static final int NOTIF_ID = 1001;
    private static final String ACTION_PLAY_PAUSE = "fun.raagnix.action.PLAY_PAUSE";
    private static final String ACTION_NEXT = "fun.raagnix.action.NEXT";
    private static final String ACTION_PREV = "fun.raagnix.action.PREV";

    private WebView webView;
    private ExoPlayer exoPlayer;
    private Equalizer equalizer;
    private MediaSession mediaSession;
    private NotificationManager notificationManager;
    private String nowVideoId = "";
    private String nowTitle = "";
    private String nowArtist = "";
    private Bitmap nowBitmap = null;
    private long lastNotifPosMs = -10000;
    private boolean eqEnabled = false;
    private final short[] eqBandLevels = new short[10];
    private float currentSpeed = 1.0f;
    private final ExecutorService executor = Executors.newCachedThreadPool();
    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private volatile int currentPlayToken = 0;
    private volatile String cachedVisitorData = "";
    private boolean progressScheduled = false;

    private final Runnable progressRunnable = new Runnable() {
        @Override
        public void run() {
            progressScheduled = false;
            if (exoPlayer != null) {
                try {
                    boolean playing = exoPlayer.isPlaying();
                    double pos = Math.max(0, exoPlayer.getCurrentPosition() / 1000.0);
                    long rawDur = exoPlayer.getDuration();
                    double dur = rawDur > 0 && rawDur != C.TIME_UNSET ? rawDur / 1000.0 : 0;
                    evalJS("window.__onPlayerProgress && window.__onPlayerProgress(" + pos + "," + dur + "," + playing + ");");
                    long posMs = Math.max(0, exoPlayer.getCurrentPosition());
                    if (playing && Math.abs(posMs - lastNotifPosMs) >= 2000) {
                        lastNotifPosMs = posMs;
                        updateMediaSessionAndNotification();
                    }
                    if (playing) {
                        scheduleProgress();
                    }
                } catch (Exception ignored) {
                }
            }
        }
    };

    private void scheduleProgress() {
        if (!progressScheduled) {
            progressScheduled = true;
            mainHandler.postDelayed(progressRunnable, 250);
        }
    }

    private void stopProgress() {
        progressScheduled = false;
        mainHandler.removeCallbacks(progressRunnable);
    }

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
        initMediaNotifications();
        executor.execute(this::ensureVisitorData);
    }

    private final BroadcastReceiver mediaActionReceiver = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            if (intent == null || intent.getAction() == null) return;
            String act = intent.getAction();
            if (ACTION_PLAY_PAUSE.equals(act)) {
                evalJS("window.__onMediaAction && window.__onMediaAction('toggle');");
            } else if (ACTION_NEXT.equals(act)) {
                evalJS("window.__onMediaAction && window.__onMediaAction('next');");
            } else if (ACTION_PREV.equals(act)) {
                evalJS("window.__onMediaAction && window.__onMediaAction('prev');");
            }
        }
    };

    private void initMediaNotifications() {
        notificationManager = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O && notificationManager != null) {
            NotificationChannel ch = new NotificationChannel(CHANNEL_ID, "Now Playing", NotificationManager.IMPORTANCE_LOW);
            ch.setDescription("Playback controls and live track updates");
            ch.setShowBadge(false);
            ch.setLockscreenVisibility(Notification.VISIBILITY_PUBLIC);
            notificationManager.createNotificationChannel(ch);
        }
        if (Build.VERSION.SDK_INT >= 33) {
            if (checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
                requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 101);
            }
        }
        mediaSession = new MediaSession(this, "RaagnixSession");
        mediaSession.setCallback(new MediaSession.Callback() {
            @Override
            public void onPlay() { evalJS("window.__onMediaAction && window.__onMediaAction('toggle');"); }
            @Override
            public void onPause() { evalJS("window.__onMediaAction && window.__onMediaAction('toggle');"); }
            @Override
            public void onSkipToNext() { evalJS("window.__onMediaAction && window.__onMediaAction('next');"); }
            @Override
            public void onSkipToPrevious() { evalJS("window.__onMediaAction && window.__onMediaAction('prev');"); }
            @Override
            public void onSeekTo(long pos) {
                if (exoPlayer != null) exoPlayer.seekTo(Math.max(0L, pos));
                updateMediaSessionAndNotification();
            }
        });
        mediaSession.setActive(true);

        IntentFilter filter = new IntentFilter();
        filter.addAction(ACTION_PLAY_PAUSE);
        filter.addAction(ACTION_NEXT);
        filter.addAction(ACTION_PREV);
        if (Build.VERSION.SDK_INT >= 33) {
            registerReceiver(mediaActionReceiver, filter, Context.RECEIVER_NOT_EXPORTED);
        } else {
            registerReceiver(mediaActionReceiver, filter);
        }
    }

    private void updateMediaSessionAndNotification() {
        if (mediaSession == null || notificationManager == null || nowTitle.isEmpty()) return;
        mainHandler.post(() -> {
            try {
                boolean playing = exoPlayer != null && exoPlayer.isPlaying();
                long posMs = exoPlayer != null ? Math.max(0L, exoPlayer.getCurrentPosition()) : 0L;
                long rawDur = exoPlayer != null ? exoPlayer.getDuration() : 0L;
                long durMs = rawDur > 0 && rawDur != C.TIME_UNSET ? rawDur : 0L;

                MediaMetadata.Builder meta = new MediaMetadata.Builder()
                        .putString(MediaMetadata.METADATA_KEY_TITLE, nowTitle)
                        .putString(MediaMetadata.METADATA_KEY_ARTIST, nowArtist.isEmpty() ? "Raagnix Music" : nowArtist)
                        .putLong(MediaMetadata.METADATA_KEY_DURATION, durMs);
                if (nowBitmap != null) {
                    meta.putBitmap(MediaMetadata.METADATA_KEY_ALBUM_ART, nowBitmap);
                }
                mediaSession.setMetadata(meta.build());

                long actions = PlaybackState.ACTION_PLAY | PlaybackState.ACTION_PAUSE | PlaybackState.ACTION_PLAY_PAUSE
                        | PlaybackState.ACTION_SKIP_TO_NEXT | PlaybackState.ACTION_SKIP_TO_PREVIOUS | PlaybackState.ACTION_SEEK_TO;
                int state = playing ? PlaybackState.STATE_PLAYING : PlaybackState.STATE_PAUSED;
                mediaSession.setPlaybackState(new PlaybackState.Builder()
                        .setActions(actions)
                        .setState(state, posMs, playing ? currentSpeed : 0f)
                        .build());

                Intent openIntent = new Intent(this, MainActivity.class);
                openIntent.setFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
                PendingIntent contentPi = PendingIntent.getActivity(this, 0, openIntent, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);

                PendingIntent prevPi = PendingIntent.getBroadcast(this, 1, new Intent(ACTION_PREV).setPackage(getPackageName()), PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
                PendingIntent ppPi = PendingIntent.getBroadcast(this, 2, new Intent(ACTION_PLAY_PAUSE).setPackage(getPackageName()), PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
                PendingIntent nextPi = PendingIntent.getBroadcast(this, 3, new Intent(ACTION_NEXT).setPackage(getPackageName()), PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);

                Notification.Builder nb = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                        ? new Notification.Builder(this, CHANNEL_ID)
                        : new Notification.Builder(this);

                nb.setSmallIcon(android.R.drawable.ic_media_play)
                        .setContentTitle(nowTitle)
                        .setContentText(nowArtist.isEmpty() ? "Raagnix Music" : nowArtist)
                        .setContentIntent(contentPi)
                        .setOngoing(playing)
                        .setOnlyAlertOnce(true)
                        .setVisibility(Notification.VISIBILITY_PUBLIC)
                        .setStyle(new Notification.MediaStyle()
                                .setMediaSession(mediaSession.getSessionToken())
                                .setShowActionsInCompactView(0, 1, 2))
                        .addAction(new Notification.Action.Builder(
                                Icon.createWithResource(this, android.R.drawable.ic_media_previous), "Previous", prevPi).build())
                        .addAction(new Notification.Action.Builder(
                                Icon.createWithResource(this, playing ? android.R.drawable.ic_media_pause : android.R.drawable.ic_media_play),
                                playing ? "Pause" : "Play", ppPi).build())
                        .addAction(new Notification.Action.Builder(
                                Icon.createWithResource(this, android.R.drawable.ic_media_next), "Next", nextPi).build());

                if (nowBitmap != null) {
                    nb.setLargeIcon(nowBitmap);
                }
                notificationManager.notify(NOTIF_ID, nb.build());
            } catch (Throwable ignored) {
            }
        });
    }

    private void evalJS(final String js) {
        mainHandler.post(() -> {
            if (webView != null) {
                webView.evaluateJavascript(js, null);
            }
        });
    }

    private void releaseEqualizer() {
        if (equalizer != null) {
            try {
                equalizer.release();
            } catch (Throwable ignored) {
            }
            equalizer = null;
        }
    }

    private void attachEqualizer(int audioSessionId) {
        if (audioSessionId == C.AUDIO_SESSION_ID_UNSET || audioSessionId == 0) return;
        releaseEqualizer();
        try {
            equalizer = new Equalizer(0, audioSessionId);
            equalizer.setEnabled(eqEnabled);
            short bands = equalizer.getNumberOfBands();
            for (short i = 0; i < bands && i < eqBandLevels.length; i++) {
                if (eqBandLevels[i] != 0) {
                    equalizer.setBandLevel(i, eqBandLevels[i]);
                }
            }
        } catch (Throwable ignored) {
            equalizer = null;
        }
    }

    private void releasePlayer() {
        stopProgress();
        releaseEqualizer();
        if (exoPlayer != null) {
            try {
                exoPlayer.release();
            } catch (Exception ignored) {
            }
            exoPlayer = null;
        }
    }

    @Override
    protected void onStart() {
        super.onStart();
        if (exoPlayer != null && exoPlayer.isPlaying()) {
            scheduleProgress();
        }
    }

    @Override
    protected void onStop() {
        stopProgress();
        super.onStop();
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
        try { unregisterReceiver(mediaActionReceiver); } catch (Throwable ignored) {}
        if (notificationManager != null) {
            try { notificationManager.cancel(NOTIF_ID); } catch (Throwable ignored) {}
        }
        if (mediaSession != null) {
            try { mediaSession.release(); } catch (Throwable ignored) {}
        }
        releasePlayer();
        executor.shutdownNow();
        super.onDestroy();
    }

    public class RaagnixBridge {
        @JavascriptInterface
        public void innerTube(final String reqId, final String endpoint, final String payloadJson, final String clientKind) {
            executor.execute(() -> {
                try {
                    String vd = ensureVisitorData();
                    String resp = postInnerTube("https://music.youtube.com/youtubei/v1/", endpoint, payloadJson, clientKind, vd);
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
                    conn.setRequestProperty("User-Agent", "Raagnix/1.2.9 (Android)");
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
        public void setNowPlaying(final String videoId, final String title, final String artist, final String thumbUrl) {
            nowVideoId = videoId != null ? videoId : "";
            nowTitle = title != null ? title : "Raagnix";
            nowArtist = artist != null ? artist : "";
            nowBitmap = null;
            lastNotifPosMs = -10000;
            updateMediaSessionAndNotification();
            if (thumbUrl != null && !thumbUrl.isEmpty()) {
                final String targetId = nowVideoId;
                executor.execute(() -> {
                    HttpURLConnection conn = null;
                    try {
                        conn = (HttpURLConnection) new URL(thumbUrl).openConnection();
                        conn.setConnectTimeout(6000);
                        conn.setReadTimeout(8000);
                        try (InputStream is = conn.getInputStream()) {
                            Bitmap bmp = BitmapFactory.decodeStream(is);
                            if (bmp != null && targetId.equals(nowVideoId)) {
                                nowBitmap = bmp;
                                updateMediaSessionAndNotification();
                            }
                        }
                    } catch (Throwable ignored) {
                    } finally {
                        if (conn != null) conn.disconnect();
                    }
                });
            }
        }

        @JavascriptInterface
        public void playVideo(final String videoId) {
            final int token = ++currentPlayToken;
            File localFile = getDownloadFile(videoId);
            if (localFile.exists() && localFile.length() > 1024) {
                ResolvedStream localStream = new ResolvedStream(android.net.Uri.fromFile(localFile).toString(), BROWSER_UA, false, 99);
                mainHandler.post(() -> {
                    if (token != currentPlayToken) return;
                    startExoPlayer(videoId, localStream, token);
                });
                return;
            }
            resolveAndStart(videoId, 0, token);
        }

        @JavascriptInterface
        public void downloadTrack(final String videoId) {
            executor.execute(() -> {
                HttpURLConnection conn = null;
                File partFile = null;
                try {
                    File dest = getDownloadFile(videoId);
                    if (dest.exists() && dest.length() > 1024) {
                        evalJS("window.__onDownloadDone && window.__onDownloadDone(" + JSONObject.quote(videoId) + ", true, 'Already downloaded');");
                        return;
                    }
                    ResolvedStream stream = resolveAudioStream(videoId, 0);
                    if (stream == null || stream.url == null || stream.url.isEmpty()) {
                        throw new Exception("Could not resolve audio stream");
                    }
                    File dir = dest.getParentFile();
                    if (dir != null && !dir.exists()) dir.mkdirs();
                    partFile = new File(dir, videoId + ".part");
                    URL url = new URL(stream.url);
                    conn = (HttpURLConnection) url.openConnection();
                    conn.setRequestMethod("GET");
                    conn.setConnectTimeout(10000);
                    conn.setReadTimeout(20000);
                    conn.setRequestProperty("User-Agent", stream.userAgent);
                    if (stream.isWeb) {
                        conn.setRequestProperty("Origin", "https://music.youtube.com");
                        conn.setRequestProperty("Referer", "https://music.youtube.com/");
                    }
                    int code = conn.getResponseCode();
                    if (code >= 400) throw new Exception("HTTP " + code);
                    try (InputStream is = conn.getInputStream(); FileOutputStream fos = new FileOutputStream(partFile)) {
                        byte[] buf = new byte[16384];
                        int n;
                        while ((n = is.read(buf)) != -1) {
                            fos.write(buf, 0, n);
                        }
                    }
                    if (!partFile.renameTo(dest)) {
                        throw new Exception("Failed to save file");
                    }
                    evalJS("window.__onDownloadDone && window.__onDownloadDone(" + JSONObject.quote(videoId) + ", true, 'Saved for offline');");
                } catch (Throwable e) {
                    if (partFile != null && partFile.exists()) partFile.delete();
                    String msg = e.getMessage() != null ? e.getMessage() : "Download failed";
                    evalJS("window.__onDownloadDone && window.__onDownloadDone(" + JSONObject.quote(videoId) + ", false, " + JSONObject.quote(msg) + ");");
                } finally {
                    if (conn != null) conn.disconnect();
                }
            });
        }

        @JavascriptInterface
        public void deleteDownload(final String videoId) {
            executor.execute(() -> {
                File f = getDownloadFile(videoId);
                if (f.exists()) f.delete();
            });
        }

        @JavascriptInterface
        public String getDownloadedIds() {
            JSONArray arr = new JSONArray();
            File dir = new File(getFilesDir(), "downloads");
            File[] files = dir.listFiles();
            if (files != null) {
                for (File f : files) {
                    String name = f.getName();
                    if (name.endsWith(".m4a") && f.length() > 1024) {
                        arr.put(name.substring(0, name.length() - 4));
                    }
                }
            }
            return arr.toString();
        }

        @JavascriptInterface
        public void pause() {
            mainHandler.post(() -> {
                if (exoPlayer != null) {
                    exoPlayer.pause();
                    stopProgress();
                    evalJS("window.__onPlayerState && window.__onPlayerState(false);");
                }
            });
        }

        @JavascriptInterface
        public void resume() {
            mainHandler.post(() -> {
                if (exoPlayer != null) {
                    exoPlayer.play();
                    scheduleProgress();
                    evalJS("window.__onPlayerState && window.__onPlayerState(true);");
                }
            });
        }

        @JavascriptInterface
        public void seekTo(final double seconds) {
            mainHandler.post(() -> {
                if (exoPlayer != null) {
                    exoPlayer.seekTo(Math.max(0L, Math.round(seconds * 1000.0)));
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

        @JavascriptInterface
        public void setSpeed(final float speed) {
            currentSpeed = Math.max(0.5f, Math.min(2.0f, speed));
            mainHandler.post(() -> {
                if (exoPlayer != null) {
                    exoPlayer.setPlaybackSpeed(currentSpeed);
                }
            });
        }

        @JavascriptInterface
        public void setEqEnabled(final boolean enabled) {
            eqEnabled = enabled;
            mainHandler.post(() -> {
                if (equalizer != null) {
                    try {
                        equalizer.setEnabled(enabled);
                    } catch (Throwable ignored) {
                    }
                }
            });
        }

        @JavascriptInterface
        public void setEqBand(final int band, final int levelMb) {
            if (band >= 0 && band < eqBandLevels.length) {
                eqBandLevels[band] = (short) levelMb;
            }
            mainHandler.post(() -> {
                if (equalizer != null && band >= 0) {
                    try {
                        if (band < equalizer.getNumberOfBands()) {
                            short[] range = equalizer.getBandLevelRange();
                            short clamped = (short) Math.max(range[0], Math.min(range[1], levelMb));
                            equalizer.setBandLevel((short) band, clamped);
                        }
                    } catch (Throwable ignored) {
                    }
                }
            });
        }

        @JavascriptInterface
        public String getEqInfo() {
            try {
                JSONObject info = new JSONObject();
                info.put("enabled", eqEnabled);
                if (equalizer != null) {
                    short bands = equalizer.getNumberOfBands();
                    short[] range = equalizer.getBandLevelRange();
                    info.put("bands", bands);
                    info.put("minMb", range[0]);
                    info.put("maxMb", range[1]);
                    JSONArray freqs = new JSONArray();
                    JSONArray levels = new JSONArray();
                    for (short i = 0; i < bands; i++) {
                        freqs.put(equalizer.getCenterFreq(i) / 1000);
                        levels.put(equalizer.getBandLevel(i));
                    }
                    info.put("freqs", freqs);
                    info.put("levels", levels);
                } else {
                    info.put("bands", 5);
                    info.put("minMb", -1500);
                    info.put("maxMb", 1500);
                }
                return info.toString();
            } catch (Throwable e) {
                return "{\"enabled\":false,\"bands\":5,\"minMb\":-1500,\"maxMb\":1500}";
            }
        }
    }

    private File getDownloadFile(String videoId) {
        String safe = videoId.replaceAll("[^a-zA-Z0-9_-]", "_");
        return new File(new File(getFilesDir(), "downloads"), safe + ".m4a");
    }

    private void resolveAndStart(final String videoId, final int startAttempt, final int token) {
        executor.execute(() -> {
            try {
                ResolvedStream stream = resolveAudioStream(videoId, startAttempt);
                if (token != currentPlayToken) return;
                if (stream == null || stream.url == null || stream.url.isEmpty()) {
                    evalJS("window.__onPlayerError && window.__onPlayerError('Could not resolve playable audio stream');");
                    return;
                }
                mainHandler.post(() -> {
                    if (token != currentPlayToken) return;
                    startExoPlayer(videoId, stream, token);
                });
            } catch (Throwable e) {
                if (token != currentPlayToken) return;
                String msg = e.getMessage() != null ? e.getMessage() : "Playback error";
                evalJS("window.__onPlayerError && window.__onPlayerError(" + JSONObject.quote(msg) + ");");
            }
        });
    }

    private void startExoPlayer(final String videoId, final ResolvedStream stream, final int token) {
        releasePlayer();
        try {
            DefaultHttpDataSource.Factory httpFactory = new DefaultHttpDataSource.Factory()
                    .setUserAgent(stream.userAgent)
                    .setAllowCrossProtocolRedirects(true)
                    .setConnectTimeoutMs(10000)
                    .setReadTimeoutMs(15000);

            exoPlayer = new ExoPlayer.Builder(this)
                    .setMediaSourceFactory(new DefaultMediaSourceFactory(httpFactory))
                    .build();

            AudioAttributes attrs = new AudioAttributes.Builder()
                    .setUsage(C.USAGE_MEDIA)
                    .setContentType(C.AUDIO_CONTENT_TYPE_MUSIC)
                    .build();
            exoPlayer.setAudioAttributes(attrs, true);
            exoPlayer.setPlaybackSpeed(currentSpeed);
            try {
                exoPlayer.setWakeMode(C.WAKE_MODE_LOCAL);
            } catch (Throwable ignored) {
            }

            exoPlayer.addListener(new Player.Listener() {
                @Override
                public void onPlaybackStateChanged(int state) {
                    if (token != currentPlayToken) return;
                    evalJS("window.__onPlayerBuffering && window.__onPlayerBuffering(" + (state == Player.STATE_BUFFERING) + ");");
                    if (state == Player.STATE_READY) {
                        attachEqualizer(exoPlayer.getAudioSessionId());
                        long rawDur = exoPlayer.getDuration();
                        double dur = rawDur > 0 && rawDur != C.TIME_UNSET ? rawDur / 1000.0 : 0;
                        evalJS("window.__onPlayerReady && window.__onPlayerReady(" + dur + ");");
                        updateMediaSessionAndNotification();
                        if (exoPlayer.isPlaying()) scheduleProgress();
                    } else if (state == Player.STATE_ENDED) {
                        stopProgress();
                        updateMediaSessionAndNotification();
                        evalJS("window.__onPlayerEnded && window.__onPlayerEnded();");
                    }
                }

                @Override
                public void onIsPlayingChanged(boolean isPlaying) {
                    if (token != currentPlayToken) return;
                    if (isPlaying) {
                        scheduleProgress();
                        updateMediaSessionAndNotification();
                        evalJS("window.__onPlayerState && window.__onPlayerState(true);");
                    } else {
                        stopProgress();
                        updateMediaSessionAndNotification();
                        if (exoPlayer != null && !exoPlayer.getPlayWhenReady()) {
                            evalJS("window.__onPlayerState && window.__onPlayerState(false);");
                        }
                    }
                }

                @Override
                public void onPlayerError(PlaybackException error) {
                    if (token != currentPlayToken) return;
                    if (stream.attemptIndex + 1 < 5) {
                        resolveAndStart(videoId, stream.attemptIndex + 1, token);
                        return;
                    }
                    stopProgress();
                    String msg = error.getMessage() != null ? error.getMessage() : "ExoPlayer error";
                    evalJS("window.__onPlayerError && window.__onPlayerError(" + JSONObject.quote(msg) + ");");
                }
            });

            exoPlayer.setMediaItem(MediaItem.fromUri(stream.url));
            exoPlayer.prepare();
            exoPlayer.play();
        } catch (Throwable e) {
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

    private ResolvedStream resolveAudioStream(String videoId, int startAttempt) {
        String visitorData = ensureVisitorData();
        String[][] attempts = {
                {"https://www.youtube.com/youtubei/v1/", "VISIONOS", VISIONOS_UA, "0"},
                {"https://www.youtube.com/youtubei/v1/", "IOS", IOS_UA, "0"},
                {"https://www.youtube.com/youtubei/v1/", "ANDROID_VR", ANDROID_VR_UA, "0"},
                {"https://music.youtube.com/youtubei/v1/", "VISIONOS", VISIONOS_UA, "0"},
                {"https://music.youtube.com/youtubei/v1/", "ANDROID_MUSIC", ANDROID_MUSIC_UA, "0"},
        };
        for (int i = Math.max(0, startAttempt); i < attempts.length; i++) {
            String[] attempt = attempts[i];
            try {
                JSONObject req = new JSONObject();
                req.put("videoId", videoId);
                req.put("contentCheckOk", true);
                req.put("racyCheckOk", true);
                String raw = postInnerTube(attempt[0], "player", req.toString(), attempt[1], visitorData);
                JSONObject root = new JSONObject(raw);
                JSONObject ps = root.optJSONObject("playabilityStatus");
                if (ps != null && !"OK".equals(ps.optString("status"))) {
                    continue;
                }
                JSONObject streaming = root.optJSONObject("streamingData");
                if (streaming == null) continue;
                String best = pickBestAudioUrl(streaming.optJSONArray("adaptiveFormats"));
                if (best == null) best = pickBestAudioUrl(streaming.optJSONArray("formats"));
                if (best == null) {
                    String hls = streaming.optString("hlsManifestUrl", "");
                    if (!hls.isEmpty()) best = hls;
                }
                if (best != null) {
                    return new ResolvedStream(best, attempt[2], "1".equals(attempt[3]), i);
                }
            } catch (Throwable ignored) {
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
        boolean isWeb = true;

        if ("VISIONOS".equals(clientKind)) {
            clientName = "VISIONOS";
            clientId = "101";
            clientVersion = "1.02";
            userAgent = VISIONOS_UA;
            isWeb = false;
        } else if ("IOS".equals(clientKind)) {
            clientName = "IOS";
            clientId = "5";
            clientVersion = "20.10.4";
            userAgent = IOS_UA;
            isWeb = false;
        } else if ("ANDROID_VR".equals(clientKind)) {
            clientName = "ANDROID_VR";
            clientId = "109";
            clientVersion = "1.60.19";
            userAgent = ANDROID_VR_UA;
            isWeb = false;
        } else if ("ANDROID_MUSIC".equals(clientKind)) {
            clientName = "ANDROID_MUSIC";
            clientId = "21";
            clientVersion = "7.21.50";
            userAgent = ANDROID_MUSIC_UA;
            isWeb = false;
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
        if ("IOS".equals(clientKind)) {
            client.put("deviceMake", "Apple");
            client.put("deviceModel", "iPhone16,2");
            client.put("osName", "iPhone");
            client.put("osVersion", "18.3.2.22D82");
        } else if ("ANDROID_MUSIC".equals(clientKind) || "ANDROID_VR".equals(clientKind)) {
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
            conn.setConnectTimeout(7000);
            conn.setReadTimeout(10000);
            conn.setRequestProperty("Content-Type", "application/json");
            conn.setRequestProperty("User-Agent", userAgent);
            conn.setRequestProperty("X-YouTube-Client-Name", clientId);
            conn.setRequestProperty("X-YouTube-Client-Version", clientVersion);
            if (visitorData != null && !visitorData.isEmpty()) {
                conn.setRequestProperty("X-Goog-Visitor-Id", visitorData);
            }
            if (isWeb) {
                conn.setRequestProperty("Origin", "https://music.youtube.com");
                conn.setRequestProperty("Referer", "https://music.youtube.com/");
            }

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
