package limits

import "testing"

// bancho-service-rs and score-service-rs have the same test with the same values.
func TestSharedWithTheOtherServices(t *testing.T) {
	for address, want := range map[string]string{
		"1.2.3.4":                "akatsuki:wrong_passwords:1.2.3.4",
		"::ffff:1.2.3.4":         "akatsuki:wrong_passwords:1.2.3.4",
		"2001:db8:1:2:3:4:5:6":   "akatsuki:wrong_passwords:2001:db8:1:2::/64",
		"2001:db8:0:0:ffff::abc": "akatsuki:wrong_passwords:2001:db8::/64",
	} {
		if got := wrongPasswordsKey(address); got != want {
			t.Errorf("wrongPasswordsKey(%q) = %q, want %q", address, got, want)
		}
	}
	if got := fingerprint("some_player", "5f4dcc3b5aa765d61d8327deb882cf99"); got != "9efd" {
		t.Errorf("fingerprint = %q", got)
	}
}
