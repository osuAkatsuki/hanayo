package limits

import (
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"net/netip"
	"time"

	"github.com/osuAkatsuki/hanayo/app/states/services"
	"gopkg.in/redis.v5"
)

// bancho-service-rs and score-service-rs use the same counts, so that nobody can go
// on guessing in the game. The key, the fingerprints and the limits have to match.
const (
	wrongPasswordsPerAddress      = 20
	wrongPasswordsPerKnownAddress = 100
	wrongPasswordWindow           = time.Hour
)

// AllowLogin has to be asked before checking the password of somebody who logs in.
// Addresses that the account was used from before can guess more, so that somebody
// else in a shared network can't easily lock its players out. userID is 0 if there
// is no such account.
func AllowLogin(address string, userID int) (bool, error) {
	wrong, err := services.RD.SCard(wrongPasswordsKey(address)).Result()
	if err != nil || wrong < wrongPasswordsPerAddress {
		return err == nil, err
	}
	if wrong >= wrongPasswordsPerKnownAddress {
		return false, nil
	}

	err = services.DB.QueryRow("SELECT 1 FROM ip_user WHERE userid = ? AND ip = ?", userID, address).Scan(new(int))
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// CountWrongPassword counts a wrong password once, however often it's tried: after a
// password change, a running game goes on sending the old one.
func CountWrongPassword(address string, account string, passwordMD5 string) error {
	key := wrongPasswordsKey(address)
	_, err := services.RD.TxPipelined(func(pipe *redis.Pipeline) error {
		pipe.SAdd(key, fingerprint(account, passwordMD5))
		pipe.Expire(key, wrongPasswordWindow)
		return nil
	})
	return err
}

// fingerprint is so short that many passwords share it, so it can't reveal one.
func fingerprint(account string, passwordMD5 string) string {
	sum := md5.Sum([]byte(account + ":" + passwordMD5))
	return hex.EncodeToString(sum[:2])
}

// wrongPasswordsKey counts an IPv6 network as one, because one customer gets all of it.
func wrongPasswordsKey(address string) string {
	if ip, err := netip.ParseAddr(address); err == nil {
		ip = ip.Unmap().WithZone("")
		address = ip.String()
		if ip.Is6() {
			address = netip.PrefixFrom(ip, 64).Masked().String()
		}
	}
	return "akatsuki:wrong_passwords:" + address
}
