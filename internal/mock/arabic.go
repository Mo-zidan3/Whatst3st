package mock

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/chomosuke9/wazzapclients/internal/model"
)

// WAZZAP_DEMO_ARABIC adds a chat in Arabic, written right-to-left, to the
// demo data. It is a rendering aid (cmd/screenshot -phone and the mobile
// UI tests check Arabic text at phone sizes) and off by default, so the
// demo data the tests count stays as it is. The build machine may have no
// Arabic font: internal/ui.LoadArabicFont loads one for that.

// addArabicChat adds the Arabic demo chat to the demo data.
func (b *Backend) addArabicChat() {
	now := b.now()
	at := func(d, h, m int) time.Time {
		y, mo, dd := now.AddDate(0, 0, -d).Date()
		return time.Date(y, mo, dd, h, m, 0, 0, now.Location())
	}
	d := &demoChat{
		ID: "arabic", Name: "ليلى حسن", Unread: 1,
		Messages: []*model.Message{
			{Text: "صباح الخير! هل جهزت تقرير المشروع؟", Time: at(0, 9, 2)},
			{FromMe: true, Text: "صباح النور 🌞 تقريباً، باقي المراجعة الأخيرة فقط", Time: at(0, 9, 5), Receipt: model.Read},
			{Text: "ممتاز، أرسله لي قبل الاجتماع الساعة الحادية عشرة", Time: at(0, 9, 7)},
			{FromMe: true, Text: "حاضر، سأرسله خلال نصف ساعة إن شاء الله", Time: at(0, 9, 8), Receipt: model.Read},
			// Mixed direction, as bidi text really arrives.
			{Text: "شكراً لك ❤️ ولا تنسَ النسخة العربية مع version 2 بالإنجليزية", Time: at(0, 9, 9)},
		},
	}
	for i, m := range d.Messages {
		m.ID = fmt.Sprintf("%s-%d", d.ID, i)
		m.ChatID = d.ID
		if m.Sender != "" && m.SenderID == "" {
			m.SenderID = strings.ToLower(m.Sender)
		}
		if m.FromMe && m.Receipt == model.Pending {
			m.Receipt = model.Read
		}
	}
	c := model.Chat{ID: d.ID, Name: d.Name, Unread: d.Unread}
	if n := len(d.Messages); n > 0 {
		c.Last = d.Messages[n-1]
		c.Time = c.Last.Time
	}
	b.chats = append(b.chats, &c)
	b.msgs[d.ID] = d.Messages
}

// wantArabicDemo reports whether the Arabic demo chat was asked for.
func wantArabicDemo() bool { return os.Getenv("WAZZAP_DEMO_ARABIC") != "" }
