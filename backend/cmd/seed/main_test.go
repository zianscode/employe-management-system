package main

import (
	"regexp"
	"testing"
	"time"

	"github.com/fajarfauzian/employe_management_frontend/backend/internal/modules/settings"
)

func TestProfilesMatchFormRules(t *testing.T) {
	lengths := map[string]int{"BCA": 10, "Mandiri": 13, "BNI": 10, "BRI": 15}
	nik := regexp.MustCompile(`^\d{16}$`)
	nip := regexp.MustCompile(`^\d{18}$`)
	npwp := regexp.MustCompile(`^\d{15,16}$`)
	seen := map[string]bool{}
	for index, p := range people {
		born, _ := time.Parse(time.DateOnly, p.born)
		joined := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
		row := profile(p, index+1, born, joined, settings.CompanySetting{AnnualLeaveQuota: 12})
		if !nik.MatchString(*row.IdentityNumber) {
			t.Errorf("%s has an invalid NIK %q", p.name, *row.IdentityNumber)
		}
		if !nip.MatchString(*row.NIP) || seen[*row.NIP] {
			t.Errorf("%s has an invalid or duplicate NIP %q", p.name, *row.NIP)
		}
		seen[*row.NIP] = true
		if !npwp.MatchString(*row.NPWPNumber) {
			t.Errorf("%s has an invalid NPWP %q", p.name, *row.NPWPNumber)
		}
		if want := lengths[p.bank]; len(*row.BankAccount) != want {
			t.Errorf("%s has a %s account with %d digits, want %d", p.name, p.bank, len(*row.BankAccount), want)
		}
	}
}

func TestWorkingDayHelpersSkipWeekendsAndHolidays(t *testing.T) {
	friday := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	monday := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	off := map[time.Time]bool{monday: true}
	if got := nextWorking(friday.AddDate(0, 0, 1), off); !got.Equal(monday.AddDate(0, 0, 1)) {
		t.Fatalf("nextWorking returned %s", got.Format(time.DateOnly))
	}
	if got := lastWorking(monday.AddDate(0, 0, 1), off, 1); !got.Equal(friday) {
		t.Fatalf("lastWorking returned %s", got.Format(time.DateOnly))
	}
}
