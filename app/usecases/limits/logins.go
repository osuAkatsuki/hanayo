package limits

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"net/netip"
	"strconv"
	"time"

	"github.com/osuAkatsuki/hanayo/app/states/services"
	"gopkg.in/redis.v5"
)

// The game server, the score server and the admin panel use the same counts, so that
// nobody can go on guessing in another place. The keys, the fingerprints and the
// limits have to match theirs.
const (
	wrongPasswordsPerAddress        = 20
	wrongPasswordsPerAccount        = 10
	wrongPasswordsPerTrustedAddress = 100
	wrongPasswordWindow             = time.Hour
)

var (
	// ErrCaptchaNeeded means that a login is only possible with a solved captcha, or
	// from an address that the account was used from before.
	ErrCaptchaNeeded         = errors.New("a captcha is needed after too many wrong passwords")
	ErrTooManyWrongPasswords = errors.New("too many wrong passwords")
)

// LoginAttempt counts as a wrong password until Succeeded is called. Counting only
// after checking the password would let many guesses through at the same moment.
type LoginAttempt struct {
	keys        []string
	fingerprint string
}

// BeginLogin has to be called before checking a password. It counts the password once
// for the address and once for the account, however often it's tried: after a password
// change, a running game goes on sending the old one. userID is 0 and name is what was
// entered if there is no such account.
func BeginLogin(address string, userID int, name string, passwordMD5 string, captchaSolved bool) (LoginAttempt, error) {
	account := name
	keys := []string{addressKey(address)}
	if userID != 0 {
		account = strconv.Itoa(userID)
		keys = append(keys, accountKey(userID))
	}
	attempt := LoginAttempt{fingerprint: fingerprint(account, passwordMD5)}

	added := make([]*redis.IntCmd, len(keys))
	counts := make([]*redis.IntCmd, len(keys))
	_, err := services.RD.TxPipelined(func(pipe *redis.Pipeline) error {
		for i, key := range keys {
			added[i] = pipe.SAdd(key, attempt.fingerprint)
			pipe.Process(redis.NewIntCmd("expire", key, int(wrongPasswordWindow.Seconds()), "nx"))
			counts[i] = pipe.SCard(key)
		}
		return nil
	})
	if err != nil {
		return attempt, err
	}
	for i, key := range keys {
		if added[i].Val() == 1 {
			attempt.keys = append(attempt.keys, key)
		}
	}

	if counts[0].Val() > wrongPasswordsPerTrustedAddress {
		return attempt, firstError(attempt.Succeeded(), ErrTooManyWrongPasswords)
	}
	tooMany := counts[0].Val() > wrongPasswordsPerAddress ||
		userID != 0 && counts[1].Val() > wrongPasswordsPerAccount
	if !tooMany || captchaSolved {
		return attempt, nil
	}
	known, err := isKnownAddress(userID, address)
	if err != nil || known {
		return attempt, err
	}
	return attempt, firstError(attempt.Succeeded(), ErrCaptchaNeeded)
}

// Succeeded takes the attempt back, because its password wasn't wrong.
func (a LoginAttempt) Succeeded() error {
	if len(a.keys) == 0 {
		return nil
	}
	_, err := services.RD.TxPipelined(func(pipe *redis.Pipeline) error {
		for _, key := range a.keys {
			pipe.SRem(key, a.fingerprint)
		}
		return nil
	})
	return err
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func isKnownAddress(userID int, address string) (bool, error) {
	var known []string
	err := services.DB.Select(&known, "SELECT ip FROM ip_user WHERE userid = ?", userID)
	for _, k := range known {
		if network(k) == network(address) {
			return true, nil
		}
	}
	return false, err
}

func addressKey(address string) string {
	return "akatsuki:wrong_passwords:address:" + network(address)
}

func accountKey(userID int) string {
	return "akatsuki:wrong_passwords:account:" + strconv.Itoa(userID)
}

// fingerprint is long enough that nobody can choose guesses that count as one.
func fingerprint(account string, passwordMD5 string) string {
	sum := md5.Sum([]byte(account + ":" + passwordMD5))
	return hex.EncodeToString(sum[:8])
}

// network counts an IPv6 network as one address, because one customer gets all of it.
func network(address string) string {
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return address
	}
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		return netip.PrefixFrom(ip, 64).Masked().String()
	}
	return ip.String()
}
