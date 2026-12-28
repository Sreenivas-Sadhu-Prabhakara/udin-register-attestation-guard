package udin

import (
	"encoding/json"
	"strings"
	"testing"
)

// An upload made before the date 60 days is known to apply carries a notice
// that it may have had only 15 days; one made on that date does not.
func TestOldUploadsAreFlagged(t *testing.T) {
	has := func(a Assessment) bool {
		for _, f := range a.Flags {
			if f.Code == "efiling-old-window" {
				return true
			}
		}
		return false
	}
	e := assessEntry()
	e.SignedOn = MustDate(2024, 7, 1)
	e.EFilingSubmittedOn = MustDate(2024, 7, 1)
	if a := Assess(e, DefaultSettings(), today); !has(a) {
		t.Fatalf("an upload on 1 July 2024 is flagged: %+v", a.Flags)
	}
	e.SignedOn, e.EFilingSubmittedOn = MustDate(2024, 7, 2), MustDate(2024, 7, 2)
	if a := Assess(e, DefaultSettings(), today); has(a) {
		t.Fatalf("an upload on 2 July 2024 is not flagged: %+v", a.Flags)
	}
}

// A register saved with the old default keeps it: the tool tells the user, it
// does not change their figure.
func TestSavedOldWindowIsKept(t *testing.T) {
	var r Register
	if err := json.Unmarshal([]byte(`{"settings":{"generationWindowDays":60,"eFilingWindowDays":15,"revocationWindowHours":48,"warnDays":10},"entries":[],"nextId":1}`), &r); err != nil {
		t.Fatal(err)
	}
	if got := r.Settings.withDefaults(); got.EFilingWindowDays != OldEFilingWindowDays {
		t.Fatalf("a saved 15 was changed to %d", got.EFilingWindowDays)
	}
}

func TestTaxYearReplacesAssessmentYear(t *testing.T) {
	last, _ := NewFinYear(2025)
	first, _ := NewFinYear(2026)
	if last.AssessmentYear() != "2026-27" || first.AssessmentYear() != "tax year 2026-27" {
		t.Fatalf("FY 2025-26 -> %q, FY 2026-27 -> %q", last.AssessmentYear(), first.AssessmentYear())
	}
}

func TestBothSetsOfFormNamesAreOffered(t *testing.T) {
	all := strings.Join(append(CommonDocumentTypes(CategoryCertificate), CommonDocumentTypes(CategoryGSTTaxAudit)...), "\n")
	for _, want := range []string{"Form 146 (remittance certificate, payments from 1 April 2026", "Form 15CB (remittance certificate, payments up to 31 March 2026)",
		"Form 26 (tax audit report, tax year 2026-27", "Form 3CA-3CD (tax audit report, section 44AB, FY 2025-26 and earlier)",
		"Form 112 (trust audit, tax year 2026-27", "Form 10B / 10BB (trust audit, FY 2025-26 and earlier)", "Form 66 (MAT", "Form 29B (MAT, FY 2025-26 and earlier)"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func flagged(a Assessment, code string) *Finding {
	for i := range a.Flags {
		if a.Flags[i].Code == code {
			return &a.Flags[i]
		}
	}
	return nil
}

// Review: a register still on the old 15 days, signed 15 Nov 2026 and uploaded
// 16 Nov 2026, seen on 29 Dec 2026. The e-filing clock (16 Nov + 15 = 1 Dec)
// has shut, but a UDIN can still be generated until 15 Nov + 59 = 13 Jan 2027:
// the next step must not say it cannot, and the row must say why it is shut.
func TestStaleWindowIsNamedWhereItDecides(t *testing.T) {
	e := assessEntry()
	e.SignedOn, e.EFilingSubmittedOn = MustDate(2026, 11, 15), MustDate(2026, 11, 16)
	old := DefaultSettings()
	old.EFilingWindowDays = OldEFilingWindowDays
	asOf := MustDate(2026, 12, 29)

	a := Assess(e, old, asOf)
	if a.Stage != StageOverdue || a.DeadlineRule != RuleEFiling || a.EFilingDeadline.String() != "2026-12-01" || a.GenerationDeadline.String() != "2027-01-13" {
		t.Fatalf("with 15 days: %+v", a)
	}
	if strings.Contains(a.NextStep, "cannot be generated") || !strings.Contains(a.NextStep, "13 Jan 2027") {
		t.Errorf("the generation window is still open: %q", a.NextStep)
	}
	if f := flagged(a, "efiling-window-stale"); f == nil || !strings.Contains(f.Message, "15 Jan 2027") {
		t.Errorf("the stale 15 must be named on the entry, with the 60-day date: %+v", a.Flags)
	}
	if flagged(a, "efiling-old-window") != nil {
		t.Error("an upload after July 2024 is not an old upload")
	}

	a = Assess(e, DefaultSettings(), asOf)
	if a.Stage != StageAwaiting || a.DaysLeft != 15 || flagged(a, "efiling-window-stale") != nil {
		t.Errorf("with 60 days: 15 days left to 13 Jan 2027 and no stale flag: %+v", a)
	}

	// Past the generation deadline too: the old advice stands.
	if a = Assess(e, old, MustDate(2027, 1, 14)); !strings.Contains(a.NextStep, "cannot be generated") {
		t.Errorf("both clocks shut: %q", a.NextStep)
	}

	// An upload before 2 July 2024 under a saved 15 gets neither notice: 15 may be right for it.
	e.SignedOn, e.EFilingSubmittedOn = MustDate(2024, 6, 10), MustDate(2024, 6, 12)
	if a = Assess(e, old, asOf); flagged(a, "efiling-old-window") != nil || flagged(a, "efiling-window-stale") != nil {
		t.Errorf("a 2024 upload judged at 15 days: %+v", a.Flags)
	}
}
