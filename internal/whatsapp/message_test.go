package whatsapp

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestSessionTextShowsLastSessionOnly(t *testing.T) {
	var all []time.Time
	start := day("2026-09-01")
	for i := 0; i < 12; i++ {
		all = append(all, start.AddDate(0, 0, i))
	}
	text := SessionText("Rahul", all[11], all, "")

	for _, want := range []string{"Dear Rahul,", "Last session: *Saturday, 12 September 2026*", "Total sessions attended: *12*"} {
		if !strings.Contains(text, want) {
			t.Errorf("SessionText missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Session history") || strings.Contains(text, "Sep 2026") {
		t.Errorf("SessionText should not list the session history:\n%s", text)
	}
	if !strings.HasSuffix(text, "Thank you.") || strings.Contains(text, "regards") {
		t.Errorf("SessionText without a signature should end with a plain thank-you:\n%s", text)
	}
	for _, banned := range []string{"₹", "rs.", "amount", "paid", "pending"} {
		if strings.Contains(strings.ToLower(text), banned) {
			t.Errorf("SessionText must not mention money (%q):\n%s", banned, text)
		}
	}
}

func TestFormatAmount(t *testing.T) {
	for in, want := range map[float64]string{0: "0", 500: "500", 1500: "1,500", 125000: "1,25,000", 10000000: "1,00,00,000", 99.5: "99.50"} {
		if got := formatAmount(in); got != want {
			t.Errorf("formatAmount(%v) = %q; want %q", in, got, want)
		}
	}
}

func TestPendingTable(t *testing.T) {
	got := pendingTable([]PendingSession{{day("2026-12-04"), 300}, {day("2026-12-01"), 1200}})
	want := "*Session fees (₹)*\n" +
		"```01 Dec 2026, Tue  1,200\n" +
		"04 Dec 2026, Fri    300\n" +
		"-----------------------\n" +
		"Total             1,500```"
	if got != want {
		t.Fatalf("pendingTable =\n%s\nwant\n%s", got, want)
	}
}

// Wider lines wrap on a phone and break the alignment (seen with the earlier bordered table).
func TestPendingTableFitsOnAPhone(t *testing.T) {
	got := pendingTable([]PendingSession{{day("2026-12-01"), 999999}, {day("2026-12-04"), 300}})
	body := strings.TrimSuffix(strings.SplitN(got, "```", 2)[1], "```")
	for _, line := range strings.Split(body, "\n") {
		if n := len([]rune(line)); n > maxLineWidth {
			t.Errorf("line is %d characters, over %d: %q", n, maxLineWidth, line)
		}
	}
}

func TestSummaryTextListsOnlyPendingSessions(t *testing.T) {
	text := SummaryText("Rahul", []PendingSession{{day("2026-09-05"), 500}}, "Dr. Dency Singwala\n(MPT, COMT, CKT)")

	for _, want := range []string{"Dear Rahul,", "summary of the session fees yet to be settled", "05 Sep 2026, Sat  500", "Total             500```\n\nThis can be settled at your convenience. For any queries, please feel free to reach out."} {
		if !strings.Contains(text, want) {
			t.Errorf("SummaryText missing %q:\n%s", want, text)
		}
	}
	for _, banned := range []string{"Paid", "Session history", "Total sessions"} {
		if strings.Contains(text, banned) {
			t.Errorf("SummaryText must leave out paid sessions (%q):\n%s", banned, text)
		}
	}
	// The summary is a courtesy note, not a demand.
	for _, harsh := range []string{"kindly clear", "pending", "due", "earliest", "overdue", "immediately"} {
		if strings.Contains(strings.ToLower(text), harsh) {
			t.Errorf("SummaryText should not sound like a demand (%q):\n%s", harsh, text)
		}
	}
	if !strings.HasSuffix(text, "Warm regards,\nDr. Dency Singwala\n(MPT, COMT, CKT)") {
		t.Errorf("SummaryText should end with the signature:\n%s", text)
	}
}

func TestSummaryTextWithNothingPending(t *testing.T) {
	text := SummaryText("Rahul", nil, "")
	if !strings.Contains(text, "no outstanding session fees") || strings.Contains(text, "```") {
		t.Errorf("SummaryText with nothing due should say so without a table:\n%s", text)
	}
}

func TestChatURLRoundTrips(t *testing.T) {
	text := "Hi Rahul,\nSessions: *2* ✅ & 1+1 more"
	raw := ChatURL("919876543210", text)
	if strings.Contains(raw, "+") {
		t.Errorf("chat URL should encode spaces as %%20, not +: %s", raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "wa.me" || u.Path != "/919876543210" {
		t.Errorf("unexpected chat URL %s", u)
	}
	if got := u.Query().Get("text"); got != text {
		t.Errorf("text = %q; want %q", got, text)
	}
}
