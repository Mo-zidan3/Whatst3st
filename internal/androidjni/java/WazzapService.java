package com.whatst3t.wazzap;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.os.Build;
import android.os.IBinder;

/**
 * The foreground service that keeps the app's process, and so its Go
 * runtime and WhatsApp connection, alive while its window is gone. Its
 * own notification is quiet and ongoing; the manifest declares its
 * foregroundServiceType dataSync.
 */
public class WazzapService extends Service {
    private static final int ID = 1;

    static {
        // libgio.so is the app itself (gogio builds it from the Go code);
        // its JNI exports are ours (WazzapReceiver's and this class').
        System.loadLibrary("gio");
    }

    @Override
    public void onCreate() {
        super.onCreate();
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        NotificationChannel ch = new NotificationChannel(Wazzap.CHANNEL_SERVICE, "Connection",
                NotificationManager.IMPORTANCE_LOW);
        nm.createNotificationChannel(ch);
        Notification n = new Notification.Builder(this, Wazzap.CHANNEL_SERVICE)
                .setSmallIcon(android.R.drawable.stat_notify_chat)
                .setContentTitle("WazzapClients is connected")
                .setContentText("Tap to open. This keeps the connection alive.")
                .setOngoing(true)
                .build();
        if (Build.VERSION.SDK_INT >= 29) {
            startForeground(ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC);
        } else {
            startForeground(ID, n);
        }
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        return START_STICKY;
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public void onDestroy() {
        nativeStopped();
        super.onDestroy();
    }

    /** Tells the Go side the service ended (internal/androidjni). */
    private native void nativeStopped();
}
