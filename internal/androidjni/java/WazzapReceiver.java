package com.whatst3t.wazzap;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/**
 * What a notification's buttons did: its Reply box, Mark as read, or the
 * notification itself, handed to the Go side (internal/androidjni).
 */
public class WazzapReceiver extends BroadcastReceiver {
    static {
        System.loadLibrary("gio");
    }

    @Override
    public void onReceive(Context ctx, Intent intent) {
        String action = intent.getAction();
        String chat = intent.getStringExtra(Wazzap.EXTRA_CHAT);
        if (chat == null) {
            return;
        }
        if (action != null && action.startsWith(Wazzap.ACTION_REPLY)) {
            String text = Wazzap.replyText(intent);
            if (!text.isEmpty()) {
                onReply(chat, text);
            }
            return;
        }
        if (action != null && action.startsWith(Wazzap.ACTION_MARK_READ)) {
            onMarkRead(chat);
            return;
        }
        if (action != null && action.startsWith(Wazzap.ACTION_OPEN)) {
            onOpen(chat);
            Intent launch = ctx.getPackageManager().getLaunchIntentForPackage(ctx.getPackageName());
            if (launch != null) {
                launch.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
                ctx.startActivity(launch);
            }
        }
    }

    private native void onReply(String chat, String text);

    private native void onMarkRead(String chat);

    private native void onOpen(String chat);
}
