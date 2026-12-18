package com.whatst3t.wazzap;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.os.Bundle;
import android.app.RemoteInput;
import android.provider.Settings;
import android.net.Uri;

/**
 * Wazzap's bridge from its Go side: the foreground service, message
 * notifications with Reply and Mark as read, and the permission requests,
 * all as static methods the JNI side of internal/androidjni calls.
 */
public class Wazzap {
    /** Messages arrive on this channel. */
    public static final String CHANNEL_MESSAGES = "wazzap_messages";
    /** The foreground service's own, quiet notification. */
    public static final String CHANNEL_SERVICE = "wazzap_service";

    public static final String ACTION_REPLY = "com.whatst3t.wazzap.REPLY";
    public static final String ACTION_MARK_READ = "com.whatst3t.wazzap.MARK_READ";
    public static final String ACTION_OPEN = "com.whatst3t.wazzap.OPEN";
    public static final String EXTRA_CHAT = "chat";
    public static final String REPLY_KEY = "reply_text";

    private static int seq = 1; // makes each chat's PendingIntents distinct

    /** The Go side's platform callback (internal/androidjni). */
    private static native void goResult0(int event, int seq, String text);

    /** Starts the foreground service that keeps the app's connection. */
    public static void startService(Context ctx) {
        setContext(ctx);
        Intent i = new Intent(ctx, WazzapService.class);
        if (Build.VERSION.SDK_INT >= 26) {
            ctx.startForegroundService(i);
        } else {
            ctx.startService(i);
        }
    }

    /** Stops it. */
    public static void stopService(Context ctx) {
        ctx.stopService(new Intent(ctx, WazzapService.class));
    }

    private static NotificationManager manager(Context ctx) {
        NotificationManager nm = (NotificationManager) ctx.getSystemService(Context.NOTIFICATION_SERVICE);
        NotificationChannel msgs = new NotificationChannel(CHANNEL_MESSAGES, "Messages", NotificationManager.IMPORTANCE_HIGH);
        NotificationChannel svc = new NotificationChannel(CHANNEL_SERVICE, "Connection", NotificationManager.IMPORTANCE_LOW);
        nm.createNotificationChannel(msgs);
        nm.createNotificationChannel(svc);
        return nm;
    }

    /**
     * Shows a message notification: one per chat, replaced when the chat's
     * next message comes, with Reply (a RemoteInput) and Mark as read
     * actions when reply is set. chat is the chat's ID, handed back with
     * every activation; id its notification's number.
     */
    public static void notify(Context ctx, int id, String chat, String title, String body, boolean silent, boolean reply) {
        NotificationManager nm = manager(ctx);
        Notification.Builder b = new Notification.Builder(ctx, CHANNEL_MESSAGES)
                .setSmallIcon(android.R.drawable.stat_notify_chat)
                .setContentTitle(title)
                .setContentText(body)
                .setAutoCancel(true)
                .setOnlyAlertOnce(false);
        if (silent) {
            b.setDefaults(0); // no sound, vibration or lights
        }
        // Clicking opens the app and opens the chat.
        Intent open = new Intent(ctx, WazzapReceiver.class)
                .setAction(ACTION_OPEN + chat)
                .putExtra(EXTRA_CHAT, chat);
        PendingIntent po = PendingIntent.getBroadcast(ctx, seq++, open,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        b.setContentIntent(po);
        if (reply) {
            Intent ri = new Intent(ctx, WazzapReceiver.class)
                    .setAction(ACTION_REPLY + chat)
                    .putExtra(EXTRA_CHAT, chat);
            PendingIntent pr = PendingIntent.getBroadcast(ctx, seq++, ri,
                    PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_MUTABLE);
            RemoteInput input = new RemoteInput.Builder(REPLY_KEY).setLabel("Reply").build();
            b.addAction(new Notification.Action.Builder(null, "Reply", pr)
                    .addRemoteInput(input).build());
            Intent mi = new Intent(ctx, WazzapReceiver.class)
                    .setAction(ACTION_MARK_READ + chat)
                    .putExtra(EXTRA_CHAT, chat);
            PendingIntent pm = PendingIntent.getBroadcast(ctx, seq++, mi,
                    PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
            b.addAction(new Notification.Action.Builder(null, "Mark as read", pm).build());
        }
        nm.notify(id, b.build());
    }

    /** Takes a chat's notification down (the chat was read). */
    public static void cancel(Context ctx, int id) {
        ((NotificationManager) ctx.getSystemService(Context.NOTIFICATION_SERVICE)).cancel(id);
    }

    /** Asks for Android 13's notification permission, from the activity. */
    public static void requestPermission(android.app.Activity act) {
        if (act == null) {
            return;
        }
        if (Build.VERSION.SDK_INT >= 33 &&
                act.checkSelfPermission("android.permission.POST_NOTIFICATIONS") !=
                        android.content.pm.PackageManager.PERMISSION_GRANTED) {
            act.requestPermissions(new String[]{"android.permission.POST_NOTIFICATIONS"}, 4700);
        }
    }

    /**
     * Opens the system's dialog that asks to keep the app out of battery
     * optimization, so the connection isn't dozed. Needs the
     * REQUEST_IGNORE_BATTERY_OPTIMIZATIONS permission the manifest
     * declares.
     */
    public static void requestIgnoreBatteryOptimizations(Context ctx) {
        try {
            Intent i = new Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS,
                    Uri.parse("package:" + ctx.getPackageName()));
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            ctx.startActivity(i);
        } catch (RuntimeException e) {
            // The setting isn't on this device: nothing to ask.
        }
    }

    /** The app's context, kept from the first call that has one. */
    static android.content.Context appContext() {
        return ctx0;
    }

    static volatile android.content.Context ctx0;

    /** Sets the app's context for the platform layer (WazzapPlatform's
     * reads run before the bridge's own calls set it). */
    public static void setContext(android.content.Context c) {
        if (c != null) {
            ctx0 = c;
        }
    }

    /** A platform callback (WazzapPlatform's answers), into the Go side. */
    public static void goResult(int event, int seq, String text) {
        goResult0(event, seq, text);
    }

    /** Reads a RemoteInput's reply text out of an action's intent. */
    static String replyText(Intent intent) {
        Bundle results = RemoteInput.getResultsFromIntent(intent);
        if (results == null) {
            return "";
        }
        CharSequence text = results.getCharSequence(REPLY_KEY);
        return text != null ? text.toString() : "";
    }
}
