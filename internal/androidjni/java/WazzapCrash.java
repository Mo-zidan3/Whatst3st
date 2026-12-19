package com.whatst3t.wazzap;

import android.content.Context;
import android.os.Build;
import android.util.Log;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.PrintWriter;
import java.io.StringWriter;
import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;

/**
 * The crash diagnostics of the port: every uncaught Java exception is
 * appended to <externalFilesDir>/crash.log (with the boot stage the app
 * had reached, and the last logcat lines of this pid), and the next
 * launch reads the log and shows it, so a crash on a device can be seen
 * without adb. The Go side appends its own crashes to the same file
 * (internal/wadebug): runtime/debug.SetCrashOutput with O_APPEND.
 *
 * boot() logs a startup stage with Log.i tag "WazzapBoot", the timeline
 * in the logcat when a crash needs correlating.
 */
public final class WazzapCrash {
    /** Logcat tag of every startup stage. */
    public static final String TAG = "WazzapBoot";
    /** Where crashes and the boot timeline go, under the app's external files dir. */
    public static final String FILE = "crash.log";

    private WazzapCrash() {}

    /** crashFile is <externalFilesDir>/crash.log, null before a context. */
    static File crashFile(Context ctx) {
        if (ctx == null) {
            return null;
        }
        File dir = ctx.getExternalFilesDir(null);
        if (dir == null) {
            return null;
        }
        return new File(dir, FILE);
    }

    /** append writes one block to the crash log, never throwing. */
    static void append(File f, String text) {
        if (f == null) {
            return;
        }
        FileOutputStream s = null;
        try {
            f.getParentFile().mkdirs();
            s = new FileOutputStream(f, true);
            s.write(text.getBytes("UTF-8"));
        } catch (IOException | RuntimeException ignored) {
            // The crash log is best effort: a full disk or a bad state
            // must not stop the handler.
        } finally {
            if (s != null) {
                try {
                    s.close();
                } catch (IOException ignored) {
                }
            }
        }
    }

    /** install() sets the uncaught-exception handler of this thread. */
    public static void install(final Context ctx) {
        boot("install crash handler");
        final Thread.UncaughtExceptionHandler prev = Thread.getDefaultUncaughtExceptionHandler();
        Thread.setDefaultUncaughtExceptionHandler(new Thread.UncaughtExceptionHandler() {
            @Override
            public void uncaughtException(Thread t, Throwable e) {
                try {
                    StringWriter sw = new StringWriter();
                    e.printStackTrace(new PrintWriter(sw));
                    append(crashFile(ctx),
                            "=== crash " + stamp() + " (thread " + t.getName() + ") ===\n"
                            + sw.toString() + "\n");
                } catch (RuntimeException ignored) {
                }
                if (prev != null) {
                    prev.uncaughtException(t, e);
                }
            }
        });
    }

    /** boot logs a startup stage: Log.i WazzapBoot, and the crash log. */
    public static void boot(String stage) {
        Log.i(TAG, stage);
        Context ctx = Wazzap.appContext();
        append(crashFile(ctx), "boot " + stamp() + " " + stage + "\n");
    }

    /** lastCrash returns the last crash's text, or null when none is logged. */
    public static String lastCrash(Context ctx) {
        File f = crashFile(ctx);
        if (f == null || !f.exists()) {
            return null;
        }
        try {
            byte[] all = readFile(f);
            if (all.length == 0) {
                return null;
            }
            String s = new String(all, "UTF-8");
            int at = s.lastIndexOf("=== crash ");
            if (at < 0) {
                return null;
            }
            return s.substring(at);
        } catch (IOException | RuntimeException e) {
            return null;
        }
    }

    /** clear forgets the crash log (the app showed it). */
    public static void clear(Context ctx) {
        File f = crashFile(ctx);
        if (f != null) {
            f.delete();
        }
    }

    /** crashLogPath returns the crash log's path, for the Go side to append to. */
    public static String crashLogPath(Context ctx) {
        File f = crashFile(ctx);
        return f == null ? "" : f.getAbsolutePath();
    }

    private static String stamp() {
        return new SimpleDateFormat("yyyy-MM-dd HH:mm:ss.SSS", Locale.US).format(new Date());
    }

    private static byte[] readFile(File f) throws IOException {
        java.io.FileInputStream in = new java.io.FileInputStream(f);
        try {
            java.io.ByteArrayOutputStream out = new java.io.ByteArrayOutputStream();
            byte[] buf = new byte[4096];
            int n;
            while ((n = in.read(buf)) > 0) {
                out.write(buf, 0, n);
            }
            return out.toByteArray();
        } finally {
            in.close();
        }
    }
}
