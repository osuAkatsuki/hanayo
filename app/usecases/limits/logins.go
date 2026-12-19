package limits

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/osuAkatsuki/hanayo/app/states/services"
	"golang.org/x/exp/slog"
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
	address     string
	userID      int
	counted     []countedKey
	fingerprint string
}

type countedKey struct {
	key string
	// isNew is false if the same password was counted before
	isNew bool
}

// BeginLogin has to be called before checking a password. It counts the password once
// for the address and once for the account, however often it's tried: after a password
// change, a running game goes on sending the old one. userID is 0 if there is no account
// for the username or email address that was entered.
func BeginLogin(address string, userID int, entered string, passwordMD5 string, captchaSolved bool) (LoginAttempt, error) {
	account := accountName(userID, entered)
	attempt := LoginAttempt{
		address:     address,
		userID:      userID,
		fingerprint: fingerprint(account, passwordMD5),
	}
	mayGoOn := func() (bool, error) {
		if captchaSolved {
			return true, nil
		}
		return isKnownAddress(userID, address)
	}

	// The account comes second, so that a refused address never touches its count.
	for _, limited := range []struct {
		key   string
		limit int64
	}{
		{"akatsuki:wrong_passwords:address:" + network(address), wrongPasswordsPerAddress},
		{"akatsuki:wrong_passwords:account:" + account, wrongPasswordsPerAccount},
	} {
		count, err := attempt.count(limited.key)
		if err != nil {
			return attempt, err
		}
		if len(attempt.counted) == 1 && count > wrongPasswordsPerTrustedAddress {
			return attempt, firstError(attempt.refuse(), ErrTooManyWrongPasswords)
		}
		if count <= limited.limit {
			continue
		}
		if allowed, err := mayGoOn(); err != nil {
			return attempt, err
		} else if !allowed {
			return attempt, firstError(attempt.refuse(), ErrCaptchaNeeded)
		}
	}
	return attempt, nil
}

func (a *LoginAttempt) count(key string) (int64, error) {
	var added, count *redis.IntCmd
	_, err := services.RD.TxPipelined(func(pipe *redis.Pipeline) error {
		added = pipe.SAdd(key, a.fingerprint)
		pipe.Process(redis.NewIntCmd("expire", key, int(wrongPasswordWindow.Seconds()), "nx"))
		count = pipe.SCard(key)
		return nil
	})
	if err != nil {
		return 0, err
	}
	a.counted = append(a.counted, countedKey{key, added.Val() == 1})
	return count.Val(), nil
}

// Failed logs a wrong password. The same one is only logged once an hour.
func (a LoginAttempt) Failed() {
	for _, counted := range a.counted {
		if counted.isNew {
			a.log(false)
			return
		}
	}
}

func (a LoginAttempt) refuse() error {
	a.log(true)
	return a.Succeeded()
}

// log never includes what was entered, because people sometimes type their password
// into the wrong field. Lines with this event are kept for a shorter time than others,
// because of the address (see config/loki in hetzner-infra).
func (a LoginAttempt) log(refused bool) {
	attributes := []any{"event", "failed_login", "ip", a.address, "refused", refused}
	if a.userID != 0 {
		attributes = append(attributes, "user_id", a.userID)
	}
	slog.Warn("Failed login", attributes...)
}

// Succeeded takes the attempt back, because its password wasn't wrong.
func (a LoginAttempt) Succeeded() error {
	for _, counted := range a.counted {
		if !counted.isNew {
			continue
		}
		if err := services.RD.SRem(counted.key, a.fingerprint).Err(); err != nil {
			return err
		}
	}
	return nil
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

// accountName tells apart how an account was found, because a captcha must not reveal
// which username an email address belongs to. Names without an account are counted too,
// so that it doesn't reveal which ones exist either.
func accountName(userID int, entered string) string {
	if userID == 0 {
		sum := md5.Sum([]byte(entered))
		return "unknown:" + hex.EncodeToString(sum[:8])
	}
	if strings.Contains(entered, "@") {
		return "email:" + strconv.Itoa(userID)
	}
	return strconv.Itoa(userID)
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
