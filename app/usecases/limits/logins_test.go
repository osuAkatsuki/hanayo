package limits

import "testing"

// The game server and the score server have the same test with the same values.
func TestSharedWithTheOtherServices(t *testing.T) {
	for address, want := range map[string]string{
		"1.2.3.4":                "akatsuki:wrong_passwords:address:1.2.3.4",
		"::ffff:1.2.3.4":         "akatsuki:wrong_passwords:address:1.2.3.4",
		"2001:db8:1:2:3:4:5:6":   "akatsuki:wrong_passwords:address:2001:db8:1:2::/64",
		"2001:db8:0:0:ffff::abc": "akatsuki:wrong_passwords:address:2001:db8::/64",
	} {
		if got := addressKey(address); got != want {
			t.Errorf("addressKey(%q) = %q, want %q", address, got, want)
		}
	}
	if got, want := accountKey(1001), "akatsuki:wrong_passwords:account:1001"; got != want {
		t.Errorf("accountKey = %q, want %q", got, want)
	}
	if got, want := fingerprint("1001", "5f4dcc3b5aa765d61d8327deb882cf99"), "ab5fdef78791e415"; got != want {
		t.Errorf("fingerprint = %q, want %q", got, want)
	}
}
