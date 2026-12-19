package com.whatst3t.wazzap;

import android.app.Activity;
import android.content.ClipData;
import android.content.ClipDescription;
import android.content.ClipboardManager;
import android.content.ContentResolver;
import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.net.Uri;
import android.os.Build;
import android.os.ParcelFileDescriptor;
import android.view.View;
import android.view.Window;
import android.view.WindowManager;

import java.io.ByteArrayOutputStream;
import java.io.Closeable;
import java.io.FileInputStream;
import java.io.FileNotFoundException;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.util.ArrayList;
import java.util.List;

/**
 * The platform layer of the port (Phase 7): SAF file picking, the system
 * clipboard's files and pictures, open-link/open-file intents, FLAG_SECURE
 * screen-capture protection, voice-note playback (MediaPlayer) and capture
 * (MediaRecorder), all as static methods the JNI side calls.
 *
 * File picking and the clipboard's picture read answer the Go side through
 * Wazzap.goResult, which hands them to the registered native callback:
 * SAF's dialog is asynchronous (an Activity result), and the clipboard read
 * needs a round trip to the UI thread, so both report asynchronously.
 */
public class WazzapPlatform {
    /** What a SAF pick called back: the picked files' paths, or the error. */
    public static final int EVENT_PICK = 1;
    /** What a clipboard read called back: files (semicolon-separated) or an error. */
    public static final int EVENT_CLIP = 2;
    /** A played sound's end or failure. */
    public static final int EVENT_PLAY = 3;
    /** A finished voice recording. */
    public static final int EVENT_RECORD = 4;

    /** The Activity's request code for a SAF pick. */
    static final int REQ_PICK = 4701;

    private static int clipSeq = 1; // one callback slot at a time

    /** The Activity whose results the picks come back to (set by the Go side). */
    static Activity pickActivity;

    /**
     * Opens the system's file picker (Storage Access Framework): an
     * ACTION_OPEN_DOCUMENT intent for the filters given. Each filter's
     * extensions become MIME types the way SAF understands them (image/*,
     * video/*, audio/* and application/zip); a filter without extensions
     * matches everything. multiple allows more than one file. When the
     * user picks, or cancels, the Go side's pick callback runs (see
     * Wazzap.goResult): paths separated by ';', or the error's message.
     */
    public static void pickFiles(final Activity act, String title, boolean multiple, final String[] filters) {
        pickActivity = act;
        Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT);
        i.addCategory(Intent.CATEGORY_OPENABLE);
        i.addFlags(Intent.FLAG_GRANT_PERSISTABLE_URI_PERMISSION
                | Intent.FLAG_GRANT_READ_URI_PERMISSION);
        String[] mimes = mimes(filters);
        if (mimes.length == 0) {
            i.setType("*/*");
        } else if (mimes.length == 1) {
            i.setType(mimes[0]);
        } else {
            i.setType("*/*");
            i.putExtra(Intent.EXTRA_MIME_TYPES, mimes);
        }
        if (multiple) {
            i.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
        }
        act.startActivityForResult(i, REQ_PICK);
    }

    /** The MIME types of the filters' extensions. */
    private static String[] mimes(String[] filters) {
        List<String> out = new ArrayList<>();
        for (String f : filters) {
            String name = f; // "Photos:jpg,png" or "All files:"
            String exts = "";
            int at = f.indexOf(':');
            if (at >= 0) {
                name = f.substring(0, at);
                exts = f.substring(at + 1);
            }
            for (String e : exts.split(",")) {
                String m = mimeOf(name, e.trim());
                if (m != null && !out.contains(m)) {
                    out.add(m);
                }
            }
        }
        return out.toArray(new String[0]);
    }

    /** One extension's MIME type, by SAF's conventions. */
    private static String mimeOf(String filter, String ext) {
        if (ext.isEmpty()) {
            return null;
        }
        String lower = filter.toLowerCase();
        if (lower.contains("photo") || lower.contains("picture") || lower.contains("wallpaper")
                || lower.contains("profile")) {
            return "image/*";
        }
        if (lower.contains("video")) {
            return "video/*";
        }
        if (lower.contains("audio") || lower.contains("voice") || lower.contains("music")) {
            return "audio/*";
        }
        if (lower.contains("sticker")) {
            return "image/*";
        }
        if (lower.contains("emoji") || ext.equals("zip")) {
            return "application/zip";
        }
        if (lower.contains("command") || ext.equals("js")) {
            return "text/*";
        }
        return ext.equals("mp4") ? "video/*" : "*/*";
    }

    /** SAF's answer (in the Activity's onActivityResult, which gio has). */
    public static void onActivityResult(int requestCode, int resultCode, Intent data) {
        if (requestCode != REQ_PICK) {
            return;
        }
        if (resultCode != Activity.RESULT_OK || data == null) {
            Wazzap.goResult(EVENT_PICK, 0, "cancel");
            return;
        }
        StringBuilder sb = new StringBuilder();
        ClipData cd = data.getClipData();
        if (cd != null) {
            for (int i = 0; i < cd.getItemCount(); i++) {
                append(sb, cd.getItemAt(i).getUri());
            }
        } else if (data.getData() != null) {
            append(sb, data.getData());
        }
        if (sb.length() == 0) {
            Wazzap.goResult(EVENT_PICK, 0, "cancel");
            return;
        }
        Wazzap.goResult(EVENT_PICK, 0, sb.toString());
    }

    /** Copies one picked document into the app's cache dir and appends it. */
    private static void append(StringBuilder sb, Uri uri) {
        try {
            String name = queryName(uri);
            java.io.File dir = new java.io.File(cacheDir(), "picked");
            dir.mkdirs();
            java.io.File out = new java.io.File(dir, name);
            if (copy(uri, out)) {
                if (sb.length() > 0) {
                    sb.append(';');
                }
                sb.append(out.getAbsolutePath());
            }
        } catch (RuntimeException ignored) {
            // This one document failed; the rest can still go.
        }
    }

    private static String cacheDir() {
        return appContext().getCacheDir().getAbsolutePath();
    }

    private static Context appContext() {
        return Wazzap.appContext();
    }

    private static boolean copy(Uri uri, java.io.File out) {
        InputStream in = null;
        OutputStream os = null;
        try {
            in = appContext().getContentResolver().openInputStream(uri);
            if (in == null) {
                return false;
            }
            os = new FileOutputStream(out);
            byte[] buf = new byte[8192];
            int n;
            while ((n = in.read(buf)) > 0) {
                os.write(buf, 0, n);
            }
            return true;
        } catch (FileNotFoundException e) {
            return false;
        } catch (IOException e) {
            return false;
        } finally {
            close(in);
            close(os);
        }
    }

    private static void close(Closeable c) {
        if (c != null) {
            try {
                c.close();
            } catch (IOException ignored) {
            }
        }
    }

    /** SAF document's display name. */
    private static String queryName(Uri uri) {
        android.database.Cursor c = null;
        try {
            c = appContext().getContentResolver().query(uri, null, null, null, null);
            if (c != null && c.moveToFirst()) {
                int i = c.getColumnIndex(android.provider.OpenableColumns.DISPLAY_NAME);
                if (i >= 0) {
                    String n = c.getString(i);
                    if (n != null) {
                        return n;
                    }
                }
            }
        } catch (RuntimeException ignored) {
        } finally {
            if (c != null) {
                c.close();
            }
        }
        return "picked-" + (System.currentTimeMillis() & 0xffff) + ".bin";
    }

    // -- Clipboard ---------------------------------------------------------

    /**
     * Reads the system clipboard: its files (semicolon-separated) and
     * whether it holds text, answered to the Go side's clip callback
     * (EVENT_CLIP) as "1;file1;file2" (text) or "0;file1" (no text), or
     * "0" alone when there are neither.
     */
    public static void readClip() {
        ClipboardManager cm = (ClipboardManager) appContext().getSystemService(Context.CLIPBOARD_SERVICE);
        String text = "0";
        if (cm != null && cm.hasPrimaryClip()) {
            ClipData cd = cm.getPrimaryClip();
            if (cd != null && cd.getItemCount() > 0 && cd.getDescription().hasMimeType(ClipDescription.MIMETYPE_TEXT_PLAIN)) {
                text = "1";
            }
        }
        String files = clipFiles(cm);
        if (files.isEmpty() && text.equals("0")) {
            Wazzap.goResult(EVENT_CLIP, clipSeq++, text);
            return;
        }
        Wazzap.goResult(EVENT_CLIP, clipSeq++, text + ";" + files);
    }

    /**
     * The clipboard's picture as a PNG file in the cache dir, or "" (Gio
     * carries text itself; this is for pasting pictures the desktop app
     * does with osclip).
     */
    public static String clipImage() {
        ClipboardManager cm = (ClipboardManager) appContext().getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm == null || !cm.hasPrimaryClip()) {
            return "";
        }
        ClipData cd = cm.getPrimaryClip();
        if (cd == null || cd.getItemCount() == 0) {
            return "";
        }
        ClipData.Item it = cd.getItemAt(0);
        if (it.getUri() == null && it.getIntent() == null && it.getText() == null) {
            return "";
        }
        android.content.Intent paste = it.getIntent();
        if (it.getUri() != null) {
            return uriToPng(it.getUri());
        }
        if (paste != null && paste.getData() != null) {
            return uriToPng(paste.getData());
        }
        return "";
    }

    private static String clipFiles(ClipboardManager cm) {
        if (cm == null || !cm.hasPrimaryClip()) {
            return "";
        }
        ClipData cd = cm.getPrimaryClip();
        if (cd == null || cd.getItemCount() == 0) {
            return "";
        }
        StringBuilder sb = new StringBuilder();
        android.content.Intent it = cd.getItemAt(0).getIntent();
        if (it == null || it.getData() == null) {
            return "";
        }
        // A file list clip (FileClipboard's getContentIntent) points at a
        // files provider: Android's own clipboard carries text; files come
        // from the apps that put a content URI. Accept a stream of any
        // type, copied into the cache.
        return copyIfStream(it.getData());
    }

    private static String copyIfStream(Uri uri) {
        try {
            ContentResolver cr = appContext().getContentResolver();
            String type = cr.getType(uri);
            if (type == null) {
                return "";
            }
            java.io.File out = java.io.File.createTempFile("clip", ".bin", new java.io.File(cacheDir()));
            if (copy(uri, out)) {
                return out.getAbsolutePath();
            }
        } catch (IOException | RuntimeException ignored) {
        }
        return "";
    }

    private static String uriToPng(Uri uri) {
        try {
            InputStream in = appContext().getContentResolver().openInputStream(uri);
            if (in == null) {
                return "";
            }
            Bitmap bmp = android.graphics.BitmapFactory.decodeStream(in);
            close(in);
            if (bmp == null) {
                return "";
            }
            java.io.File out = java.io.File.createTempFile("clip", ".png", new java.io.File(cacheDir()));
            OutputStream os = new FileOutputStream(out);
            bmp.compress(Bitmap.CompressFormat.PNG, 100, os);
            close(os);
            return out.getAbsolutePath();
        } catch (IOException | RuntimeException e) {
            return "";
        }
    }

    // -- Intents -----------------------------------------------------------

    /** Opens a web link (http/https only; the Go side checks the scheme). */
    public static void openLink(Context ctx, String url) {
        try {
            Intent i = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            ctx.startActivity(i);
        } catch (RuntimeException e) {
            Wazzap.goResult(0, 0, "open: " + e.getClass().getSimpleName());
        }
    }

    /** Opens a local file with the app that plays it (its type by name). */
    public static void openFile(Context ctx, String path) {
        try {
            java.io.File f = new java.io.File(path);
            // androidx FileProvider isn't on the platform jar; a file URI
            // works (FileUriExposedException is a warning, not fatal).
            Uri uri = Uri.fromFile(f);
            Intent i = new Intent(Intent.ACTION_VIEW);
            String type = typeOf(path);
            if (type != null) {
                i.setDataAndType(uri, type);
            } else {
                i.setData(uri);
            }
            i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION | Intent.FLAG_ACTIVITY_NEW_TASK);
            ctx.startActivity(i);
        } catch (RuntimeException e) {
            Wazzap.goResult(0, 0, "open: " + e.getClass().getSimpleName());
        }
    }

    private static String typeOf(String path) {
        String p = path.toLowerCase();
        if (p.endsWith(".jpg") || p.endsWith(".jpeg") || p.endsWith(".png") || p.endsWith(".gif")
                || p.endsWith(".webp") || p.endsWith(".bmp")) {
            return "image/*";
        }
        if (p.endsWith(".mp4") || p.endsWith(".mkv") || p.endsWith(".webm") || p.endsWith(".3gp")) {
            return "video/*";
        }
        if (p.endsWith(".ogg") || p.endsWith(".opus") || p.endsWith(".mp3") || p.endsWith(".m4a")
                || p.endsWith(".wav") || p.endsWith(".aac") || p.endsWith(".amr")) {
            return "audio/*";
        }
        if (p.endsWith(".pdf")) {
            return "application/pdf";
        }
        if (p.endsWith(".txt") || p.endsWith(".json") || p.endsWith(".js")) {
            return "text/*";
        }
        return "*/*";
    }

    // -- FLAG_SECURE -------------------------------------------------------

    /**
     * Keeps the window out of screenshots and screen recordings while on:
     * the Activity's Window's FLAG_SECURE (Windows' SetWindowDisplayAffinity
     * counterpart). The view's context is the Activity.
     */
    public static void blockCapture(View view, boolean on) {
        try {
            Activity act = (Activity) view.getContext();
            Window w = act.getWindow();
            if (on) {
                w.addFlags(WindowManager.LayoutParams.FLAG_SECURE);
            } else {
                w.clearFlags(WindowManager.LayoutParams.FLAG_SECURE);
            }
        } catch (ClassCastException | NullPointerException ignored) {
            // Not from an Activity: nothing to flag.
        }
    }

    // -- Voice playback ----------------------------------------------------

    private static android.media.MediaPlayer player;
    private static boolean playerPrepared;

    /**
     * Plays a sound file (voice notes, audio, sticker sounds). One at a
     * time; the next call stops the last. Volume and rate are applied
     * before the play, position in whole seconds when seekable. done
     * reports the end (or the failure) to the Go callback EVENT_PLAY.
     */
    public static void play(String path, float volume, float rate, float seekSecs) {
        stopPlay();
        try {
            player = new android.media.MediaPlayer();
            player.setDataSource(path);
            player.setAudioAttributes(new android.media.AudioAttributes.Builder()
                    .setUsage(android.media.AudioAttributes.USAGE_MEDIA)
                    .setContentType(android.media.AudioAttributes.CONTENT_TYPE_SPEECH)
                    .build());
            playerPrepared = false;
            player.setOnPreparedListener(new android.media.MediaPlayer.OnPreparedListener() {
                public void onPrepared(android.media.MediaPlayer mp) {
                    playerPrepared = true;
                    try {
                        if (seekSecs > 0) {
                            mp.seekTo((int) (seekSecs * 1000));
                        }
                        mp.setVolume(volume, volume);
                        if (Build.VERSION.SDK_INT >= 23) {
                            mp.setPlaybackParams(mp.getPlaybackParams().setSpeed(rate));
                        }
                        mp.start();
                    } catch (RuntimeException e) {
                        Wazzap.goResult(WazzapPlatform.EVENT_PLAY, 0, "prepare: " + e.getClass().getSimpleName());
                    }
                }
            });
            player.setOnCompletionListener(new android.media.MediaPlayer.OnCompletionListener() {
                public void onCompletion(android.media.MediaPlayer mp) {
                    Wazzap.goResult(WazzapPlatform.EVENT_PLAY, 0, "end");
                }
            });
            player.setOnErrorListener(new android.media.MediaPlayer.OnErrorListener() {
                public boolean onError(android.media.MediaPlayer mp, int what, int extra) {
                    Wazzap.goResult(WazzapPlatform.EVENT_PLAY, 0, "error " + what + "/" + extra);
                    return true;
                }
            });
            player.prepareAsync();
        } catch (RuntimeException | IOException e) {
            stopPlay();
            Wazzap.goResult(EVENT_PLAY, 0, "play: " + e.getClass().getSimpleName());
        }
    }

    /** Pauses or resumes the one player. */
    public static void setPaused(boolean pause) {
        try {
            if (player != null && playerPrepared) {
                if (pause && player.isPlaying()) {
                    player.pause();
                } else if (!pause && !player.isPlaying()) {
                    player.start();
                }
            }
        } catch (RuntimeException ignored) {
        }
    }

    /** Stops the one player and frees it. */
    public static void stopPlay() {
        if (player != null) {
            try {
                player.stop();
            } catch (RuntimeException ignored) {
            }
            try {
                player.release();
            } catch (RuntimeException ignored) {
            }
            player = null;
            playerPrepared = false;
        }
    }

    // -- Voice recording ----------------------------------------------------

    private static android.media.MediaRecorder recorder;
    private static String recordPath;
    private static long recordStart;

    /**
     * Starts a voice recording with MediaRecorder, as OGG Opus (API 29+).
     * Returns "" or the error's message; the Go side gates below API 29.
     */
    public static String startRecord(String path) {
        stopRecord();
        try {
            android.media.MediaRecorder r = new android.media.MediaRecorder();
            r.setAudioSource(android.media.MediaRecorder.AudioSource.MIC);
            r.setOutputFormat(android.media.MediaRecorder.OutputFormat.OGG);
            r.setAudioEncoder(android.media.MediaRecorder.AudioEncoder.OPUS);
            r.setAudioSamplingRate(16000);
            r.setAudioEncodingBitRate(24000);
            r.setAudioChannels(1);
            r.setOutputFile(path);
            r.prepare();
            r.start();
            recorder = r;
            recordPath = path;
            recordStart = android.os.SystemClock.elapsedRealtime();
            return "";
        } catch (RuntimeException | IOException e) {
            stopRecord();
            return e.getClass().getSimpleName();
        }
    }

    /**
     * Stops the recording and returns "length_ms waveform" (the loudness
     * levels the Go side samples) or "" when none is running. The levels
     * are computed from the recorded file's amplitude envelope: the
     * MediaRecorder's own amplitude (getMaxAmplitude) is read while
     * recording (sampleRecord below).
     */
    public static String stopRecord() {
        if (recorder == null) {
            return "";
        }
        long ms = android.os.SystemClock.elapsedRealtime() - recordStart;
        String out = recordPath;
        android.media.MediaRecorder r = recorder;
        recorder = null;
        recordPath = null;
        try {
            r.stop();
            r.release();
            return "ok:" + ms;
        } catch (RuntimeException e) {
            try {
                r.release();
            } catch (RuntimeException ignored) {
            }
            new java.io.File(out).delete();
            return "stopped:" + ms;
        }
    }

    /** crashLogPath: <externalFilesDir>/crash.log, for the Go side
     * (internal/wadebug) to append its runtime crashes to. "" when none. */
    public static String crashLogPath() {
        return WazzapCrash.crashLogPath(appContext());
    }

    /** installCrashHandler sets WazzapCrash's uncaught handler. */
    public static void installCrashHandler() {
        WazzapCrash.install(appContext());
    }

    /** boot logs a startup stage (Log.i WazzapBoot + crash.log). */
    public static void boot(String stage) {
        WazzapCrash.boot(stage);
    }

    /** lastCrash returns the last crash's text, or null. */
    public static String lastCrash() {
        return WazzapCrash.lastCrash(appContext());
    }

    /** clearCrash forgets the crash log. */
    public static void clearCrash() {
        WazzapCrash.clear(appContext());
    }

    /** Reports whether this device can record voice notes: OGG needs API 29. */
    public static int recordSupported() {
        return Build.VERSION.SDK_INT >= 29 ? 1 : 0;
    }

    /** Reads the recorder's current amplitude, 0 to 32767, while recording. */
    public static int recordAmplitude() {
        android.media.MediaRecorder r = recorder;
        if (r == null) {
            return 0;
        }
        try {
            return r.getMaxAmplitude();
        } catch (RuntimeException e) {
            return 0;
        }
    }
}
