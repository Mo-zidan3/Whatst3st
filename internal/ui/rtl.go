package ui

import "gioui.org/io/system"

// rtlDominant reports whether txt reads right-to-left: the first strong
// directional rune in it (an Arabic or Hebrew letter, the RTL marks) is
// one of the right-to-left ones. The shaper anchors a paragraph's lines
// by the Locale's direction, which defaults to the system's (LTR on the
// devices this app has run on); an Arabic paragraph shaped LTR anchors
// its lines left and clips them at a bubble's left edge. Shaping such a
// paragraph with an RTL Locale anchors it right, as WhatsApp does.
func rtlDominant(txt string) bool {
	for _, r := range txt {
		switch {
		case r >= 0x0590 && r <= 0x05FF, // Hebrew
			r >= 0x0600 && r <= 0x06FF,            // Arabic
			r >= 0x0700 && r <= 0x074F,            // Syriac
			r >= 0x0750 && r <= 0x077F,            // Arabic supplement
			r >= 0x0780 && r <= 0x07BF,            // Thaana
			r >= 0xFB1D && r <= 0xFDFF,            // Hebrew presentation forms
			r >= 0xFE70 && r <= 0xFEFF,            // Arabic presentation forms
			r == 0x200F, r == 0x202B, r == 0x061C: // RTL marks
			return true
		case r >= 0x0041 && r <= 0x005A, r >= 0x0061 && r <= 0x007A, // Latin
			r >= 0x0030 && r <= 0x0039: // digits
			return false
		}
	}
	return false
}

// textLocale returns the locale to shape txt with: l, with its direction
// flipped to RTL when txt reads right-to-left.
func textLocale(l system.Locale, txt string) system.Locale {
	if rtlDominant(txt) {
		l.Direction = system.RTL
	}
	return l
}
