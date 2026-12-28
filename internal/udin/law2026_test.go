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
