package parse

import "testing"

func TestCleanHeadingKeepsIdentifierUnderscores(t *testing.T) {
	for in, want := range map[string]string{
		"user_accounts table":     "user_accounts table",
		"`X_COMPANY_ID`":          "X_COMPANY_ID",
		`user\_accounts`:          "user_accounts",
		"_emphasis_ and __bold__": "emphasis and bold",
		"*a* **b**":               "a b",
		"készlet_mozgás":          "készlet_mozgás",
	} {
		if got := cleanHeading(in); got != want {
			t.Errorf("cleanHeading(%q) = %q, want %q", in, got, want)
		}
	}
}
