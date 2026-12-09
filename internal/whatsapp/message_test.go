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

func TestHistoryTables(t *testing.T) {
	got := historyTables([]time.Time{day("2026-10-02"), day("2026-09-28"), day("2026-09-30")})
	want := "*September 2026* (2 sessions)\n" +
		"```| No | Date             |\n" +
		"|----|------------------|\n" +
		"| 1  | 28 Sep 2026, Mon |\n" +
		"| 2  | 30 Sep 2026, Wed |```\n" +
		"\n" +
		"*October 2026* (1 session)\n" +
		"```| No | Date             |\n" +
		"|----|------------------|\n" +
		"| 1  | 02 Oct 2026, Fri |```"
	if got != want {
		t.Fatalf("historyTables =\n%s\nwant\n%s", got, want)
	}
	if historyTables(nil) != "" {
		t.Errorf("historyTables(nil) should be empty")
	}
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

func TestAmountsTable(t *testing.T) {
	got := amountsTable(Amounts{Paid: 112000, Pending: 3000.5})
	want := "*Payment summary (₹)*\n" +
		"```| Paid    |    1,12,000 |\n" +
		"| Pending |    3,000.50 |\n" +
		"|---------|-------------|\n" +
		"| Total   | 1,15,000.50 |```"
	if got != want {
		t.Fatalf("amountsTable =\n%s\nwant\n%s", got, want)
	}
}

func TestFormatAmount(t *testing.T) {
	for in, want := range map[float64]string{0: "0", 500: "500", 1500: "1,500", 125000: "1,25,000", 10000000: "1,00,00,000", 99.5: "99.50"} {
		if got := formatAmount(in); got != want {
			t.Errorf("formatAmount(%v) = %q; want %q", in, got, want)
		}
	}
}

func TestSummaryTextListsAllDatesAndAmounts(t *testing.T) {
	all := []time.Time{day("2026-08-30"), day("2026-09-05"), day("2026-09-02")}
	text := SummaryText("Rahul", all, Amounts{Paid: 1000, Pending: 500}, "Dr. Dency Singwala\n(MPT, COMT, CKT)")

	for _, want := range []string{"Dear Rahul,", "Total sessions attended: *3*", "Last session: *Saturday, 05 September 2026*", "Session history:\n\n*August 2026* (1 session)\n```", "| 2  | 05 Sep 2026, Sat |```\n\n*Payment summary (₹)*\n```| Paid    | 1,000 |", "| Total   | 1,500 |```\n\nFor any queries"} {
		if !strings.Contains(text, want) {
			t.Errorf("SummaryText missing %q:\n%s", want, text)
		}
	}
	if !strings.HasSuffix(text, "Warm regards,\nDr. Dency Singwala\n(MPT, COMT, CKT)") {
		t.Errorf("SummaryText should end with the signature:\n%s", text)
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
