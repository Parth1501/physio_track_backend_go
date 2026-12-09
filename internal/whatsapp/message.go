package whatsapp

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const fullDateLayout = "Monday, 02 January 2006"

// message is the shared layout of every patient message: greeting, intro, key facts,
// an optional table, outro and signature. Only the on-demand summary carries amounts;
// the message after each session leaves money out.
type message struct {
	name      string
	intro     string
	facts     []string
	table     string
	outro     string
	signature string
}

// PendingSession is a session that is not fully paid; Due is what is still owed for it.
type PendingSession struct {
	Date time.Time
	Due  float64
}

// SessionText builds the short message sent after a session is recorded: the session just
// completed and the running total.
func SessionText(name string, session time.Time, all []time.Time, signature string) string {
	return message{
		name:  name,
		intro: "This is to confirm that your physiotherapy session has been completed.",
		facts: []string{
			"Last session: " + bold(session.Format(fullDateLayout)),
			"Total sessions attended: " + bold(strconv.Itoa(len(all))),
		},
		outro:     "We look forward to seeing you at your next session.",
		signature: signature,
	}.String()
}

// SummaryText builds the fee summary the physiotherapist sends on demand: only the sessions not
// yet settled and their total. Paid sessions are left out. The wording is deliberately gentle,
// an account summary for reference rather than a demand for payment.
func SummaryText(name string, pending []PendingSession, signature string) string {
	if len(pending) == 0 {
		return message{
			name:      name,
			intro:     "Thank you for continuing your physiotherapy sessions with us. There are no outstanding session fees on your account at the moment.",
			outro:     "We look forward to seeing you at your next session.",
			signature: signature,
		}.String()
	}
	return message{
		name:      name,
		intro:     "Thank you for continuing your physiotherapy sessions with us. For your reference, here is a summary of the session fees yet to be settled.",
		table:     pendingTable(pending),
		outro:     "This can be settled at your convenience. If you have any questions, please feel free to reach out.",
		signature: signature,
	}.String()
}

// ChatURL returns a click-to-chat link that opens the patient's chat with the text pre-filled.
// Spaces are sent as %20 because some WhatsApp clients show "+" literally.
func ChatURL(phone, text string) string {
	return "https://wa.me/" + phone + "?text=" + strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
}

func (m message) String() string {
	var b strings.Builder
	if name := strings.TrimSpace(m.name); name != "" {
		b.WriteString("Dear " + name + ",\n\n")
	} else {
		b.WriteString("Dear Patient,\n\n")
	}
	b.WriteString(m.intro + "\n")
	if len(m.facts) > 0 {
		b.WriteString("\n")
	}
	for _, f := range m.facts {
		b.WriteString(f + "\n")
	}
	if m.table != "" {
		b.WriteString("\n" + m.table + "\n")
	}
	b.WriteString("\n" + m.outro + "\n\n")
	// The signature may span several lines (name, qualifications).
	if s := strings.TrimSpace(m.signature); s != "" {
		b.WriteString("Warm regards,\n" + s)
	} else {
		b.WriteString("Thank you.")
	}
	return b.String()
}

// bold uses WhatsApp's *text* formatting.
func bold(s string) string {
	return "*" + s + "*"
}

// pendingTable renders the unsettled sessions oldest first with the amount for each, then the total.
// WhatsApp only keeps the columns aligned in monospace, so the list is wrapped in ``` (opening and
// closing on the first and last rows, as WhatsApp ignores markers that sit on their own line). The
// ₹ sign stays in the bold heading because it is not the same width as other characters in
// WhatsApp's monospace font.
//
// Phones wrap monospace text at about 30 characters, which broke a bordered table across lines,
// so this is a plain two-column list kept within maxLineWidth.
//
//	*Session fees (₹)*
//	01 Dec 2026, Tue    600
//	04 Dec 2026, Fri    800
//	-----------------------
//	Total             1,400
func pendingTable(pending []PendingSession) string {
	sorted := append([]PendingSession(nil), pending...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Date.Before(sorted[j].Date) })

	var total float64
	for _, p := range sorted {
		total += p.Due
	}
	w := len(formatAmount(total))
	for _, p := range sorted {
		w = max(w, len(formatAmount(p.Due)))
	}
	var rows []string
	for _, p := range sorted {
		rows = append(rows, fmt.Sprintf("%s  %*s", p.Date.Format(listDateLayout), w, formatAmount(p.Due)))
	}
	rows = append(rows, strings.Repeat("-", len(listDateLayout)+2+w),
		fmt.Sprintf("%-*s  %*s", len(listDateLayout), "Total", w, formatAmount(total)))
	return bold("Session fees (₹)") + "\n```" + strings.Join(rows, "\n") + "```"
}

// listDateLayout is 16 characters wide, leaving room for totals up to 99,99,999 within maxLineWidth.
const listDateLayout = "02 Jan 2006, Mon"

// maxLineWidth is how many monospace characters fit on a phone screen in WhatsApp without wrapping.
const maxLineWidth = 28

// formatAmount uses Indian digit grouping (1,25,000) and drops paise when they are zero.
func formatAmount(v float64) string {
	whole, frac, _ := strings.Cut(strconv.FormatFloat(v, 'f', 2, 64), ".")
	if len(whole) > 3 {
		head, groups := whole[:len(whole)-3], []string{whole[len(whole)-3:]}
		for len(head) > 2 {
			groups = append([]string{head[len(head)-2:]}, groups...)
			head = head[:len(head)-2]
		}
		whole = strings.Join(append([]string{head}, groups...), ",")
	}
	if frac == "00" {
		return whole
	}
	return whole + "." + frac
}
