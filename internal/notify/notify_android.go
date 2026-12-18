//go:build android

package notify

import (
	"hash/fnv"
	"strings"

	"github.com/chomosuke9/wazzapclients/internal/androidjni"
)

// Notifications on Android: internal/androidjni shows them (its Java
// side, packed in android-bridge.jar, builds them with Reply and Mark as
// read actions) and hands their activations back. Replacing a chat's
// notification and taking it down when the chat is read work by the
// notification's number, one per chat.

var (
	ids  = map[string]int{} // a chat's notification number
	rev  = map[int]string{} // and back
	opts Options
)

// Init takes the options and wires the Java side's activations in.
func Init(o Options) error {
	opts = o
	androidjni.SetHandler(func(e androidjni.Event) {
		if o.Activate == nil {
			return
		}
		switch e.Kind {
		case androidjni.EventReply:
			go o.Activate(Activation{ID: e.ID, Action: Reply, Text: e.Text})
		case androidjni.EventMarkRead:
			go o.Activate(Activation{ID: e.ID, Action: MarkRead})
		case androidjni.EventOpen:
			go o.Activate(Activation{ID: e.ID, Action: Open})
		}
	})
	return nil
}

// notifID is a chat's notification number: stable, and positive.
func notifID(id string) int {
	h := fnv.New32a()
	h.Write([]byte(id))
	n := int(h.Sum32() & 0x7fffffff)
	if n == 0 {
		n = 1
	}
	ids[id], rev[n] = n, id
	return n
}

// Show shows n, replacing the notification of the same chat.
func Show(n Notification) {
	body := n.Body
	if n.Footer != "" {
		body = strings.TrimSpace(body + "\n" + n.Footer)
	}
	_ = androidjni.Notify(notifID(n.ID), n.ID, n.Title, body, n.Silent, n.Reply)
}

// Remove takes the notification of chat id down.
func Remove(id string) {
	if n, ok := ids[id]; ok {
		delete(ids, id)
		delete(rev, n)
		_ = androidjni.Cancel(id, n)
	}
}

// Close does nothing: the service owns the process's lifetime (the
// notifications die with it).
func Close() {}
