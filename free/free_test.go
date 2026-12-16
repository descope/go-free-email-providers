package free

import (
	"testing"
)

func TestNonFreeEmails(t *testing.T) {
	nonBurnerEmails := []string{
		"meir@descope.com",
		"1@corp1.com",
	}
	for _, email := range nonBurnerEmails {
		if ok := IsFreeEmail(email); ok {
			t.Errorf("%s should not be considered burner email", email)
		}
	}
}

func TestFreeEmails(t *testing.T) {
	burnerEmails := []string{
		"hello@protonmail.com",
		"hello@gmail.com",
		"hello@yahoo.com",
		"hello@gmail.com",
		"my.name@hotmail.com",
		"hello@outlook.com",
		"hello@protonmail.com",
	}
	for _, email := range burnerEmails {
		if ok := IsFreeEmail(email); !ok {
			t.Errorf("%s should be considered burner email", email)
		}
	}
}

func TestNonFreeDomains(t *testing.T) {
	nonBurnerDomains := []string{
		"descope.com",
		"corp1.com",
	}
	for _, email := range nonBurnerDomains {
		if ok := IsFreeDomain(email); ok {
			t.Errorf("%s should not be considered burner domain", email)
		}
	}
}

func TestFreeDomains(t *testing.T) {
	burnerEmails := []string{
		"protonmail.com",
		"gmail.com",
	}
	for _, email := range burnerEmails {
		if ok := IsFreeDomain(email); !ok {
			t.Errorf("%s should be considered burner domain", email)
		}
	}
}

func TestCaseInsensitiveEmail(t *testing.T) {
	emails := []string{
		"hello@Gmail.COM",
		"hello@GMAIL.COM",
		"Hello@Gmail.Com",
		"hello@Yahoo.com",
	}
	for _, email := range emails {
		if ok := IsFreeEmail(email); !ok {
			t.Errorf("%s should be considered free email (case-insensitive)", email)
		}
	}
}

func TestCaseInsensitiveDomain(t *testing.T) {
	domains := []string{
		"Gmail.COM",
		"GMAIL.COM",
		"ProtonMail.Com",
	}
	for _, domain := range domains {
		if ok := IsFreeDomain(domain); !ok {
			t.Errorf("%s should be considered free domain (case-insensitive)", domain)
		}
	}
}

func TestFormerFreeDomains(t *testing.T) {
	domains := []string{
		"poetic.com",
	}
	for _, domain := range domains {
		if IsFreeDomain(domain) {
			t.Errorf("%s is no longer a free email domain", domain)
		}
	}
}
