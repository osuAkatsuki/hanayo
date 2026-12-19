// Package limits counts how often something was done, so that it can be refused
// when it's too often. The counts are in redis, so they survive a restart.
package limits

import (
	"fmt"
	"time"

	"github.com/osuAkatsuki/hanayo/app/states/services"
	"gopkg.in/redis.v5"
)

const passwordChecksPerHour = 10

// Count returns how often the key was counted, including now, since its window began.
func Count(key string, window time.Duration) (int64, error) {
	var count *redis.IntCmd
	_, err := services.RD.TxPipelined(func(pipe *redis.Pipeline) error {
		pipe.SetNX(key, 0, window)
		count = pipe.Incr(key)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count.Val(), nil
}

// AllowPasswordCheck has to be asked before checking the password of somebody who
// is already logged in, so that a stolen session can't be used to guess it.
func AllowPasswordCheck(userID int) (bool, error) {
	checks, err := Count(fmt.Sprintf("hanayo:password_checks:%d", userID), time.Hour)
	return checks <= passwordChecksPerHour, err
}
