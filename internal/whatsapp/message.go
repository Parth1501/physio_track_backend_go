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
// session history, amounts, outro and signature. Only the on-demand summary carries
// amounts; the message after each session leaves money out.
type message struct {
	name         string
	intro        string
	facts        []string
	historyTitle string
	history      []time.Time
	amounts      *Amounts
	outro        string
	signature    string
}

// Amounts is the patient's payment position across all sessions.
type Amounts struct {
	Paid    float64
	Pending float64
}

// SessionText builds the short message sent after a session is recorded: the session just
// completed and the running total. The full date list is left to SummaryText.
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

// SummaryText builds the full session history message the physiotherapist sends on demand,
// ending with the paid, pending and total amounts.
func SummaryText(name string, all []time.Time, amounts Amounts, signature string) string {
	facts := []string{"Total sessions attended: " + bold(strconv.Itoa(len(all)))}
	if last, ok := latest(all); ok {
		facts = append(facts, "Last session: "+bold(last.Format(fullDateLayout)))
	}
	return message{
		name:         name,
		intro:        "Please find below a summary of your physiotherapy sessions.",
		facts:        facts,
		historyTitle: "Session history:",
		history:      all,
		amounts:      &amounts,
		outro:        "For any queries, please feel free to reach out.",
		signature:    signature,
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
	b.WriteString(m.intro + "\n\n")
	for _, f := range m.facts {
		b.WriteString(f + "\n")
	}
	if tables := historyTables(m.history); tables != "" {
		b.WriteString("\n" + m.historyTitle + "\n\n" + tables + "\n")
	}
	if m.amounts != nil {
		b.WriteString("\n" + amountsTable(*m.amounts) + "\n")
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

func latest(dates []time.Time) (time.Time, bool) {
	var last time.Time
	for _, d := range dates {
		if d.After(last) {
			last = d
		}
	}
	return last, !last.IsZero()
}

type monthDates struct {
	month string
	dates []time.Time
}

// groupByMonth groups dates oldest first by month, e.g. {"October 2026", [01 Oct, 02 Oct]}.
func groupByMonth(dates []time.Time) []monthDates {
	sorted := append([]time.Time(nil), dates...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Before(sorted[j]) })

	var groups []monthDates
	for _, d := range sorted {
		m := d.Format("January 2006")
		if len(groups) == 0 || groups[len(groups)-1].month != m {
			groups = append(groups, monthDates{month: m})
		}
		last := &groups[len(groups)-1]
		last.dates = append(last.dates, d)
	}
	return groups
}

// historyTables renders one table per month, with a row per session. WhatsApp only keeps the
// columns aligned in monospace, so each table is wrapped in ``` (opening and closing on the
// first and last rows, as WhatsApp ignores markers that sit on their own line).
//
//	*September 2026* (2 sessions)
//	| No | Date             |
//	|----|------------------|
//	| 1  | 28 Sep 2026, Mon |
//	| 2  | 30 Sep 2026, Wed |
func historyTables(dates []time.Time) string {
	var tables []string
	for _, g := range groupByMonth(dates) {
		rows := []string{
			"| No | Date             |",
			"|----|------------------|",
		}
		for i, d := range g.dates {
			rows = append(rows, fmt.Sprintf("| %-2d | %s |", i+1, d.Format("02 Jan 2006, Mon")))
		}
		tables = append(tables, bold(g.month)+" ("+sessionCount(len(g.dates))+")\n```"+strings.Join(rows, "\n")+"```")
	}
	return strings.Join(tables, "\n\n")
}

// amountsTable renders the payment position as a monospace table. The ₹ sign stays in the
// bold heading because it is not the same width as other characters in WhatsApp's monospace font.
//
//	*Payment summary (₹)*
//	| Paid    | 12,000 |
//	| Pending |  3,000 |
//	|---------|--------|
//	| Total   | 15,000 |
func amountsTable(a Amounts) string {
	paid, pending, total := formatAmount(a.Paid), formatAmount(a.Pending), formatAmount(a.Paid+a.Pending)
	w := max(len(paid), len(pending), len(total))
	row := func(label, amount string) string {
		return fmt.Sprintf("| %-7s | %*s |", label, w, amount)
	}
	rows := []string{
		row("Paid", paid),
		row("Pending", pending),
		"|---------|" + strings.Repeat("-", w+2) + "|",
		row("Total", total),
	}
	return bold("Payment summary (₹)") + "\n```" + strings.Join(rows, "\n") + "```"
}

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

func sessionCount(n int) string {
	if n == 1 {
		return "1 session"
	}
	return strconv.Itoa(n) + " sessions"
}
