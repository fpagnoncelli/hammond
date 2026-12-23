package service

import (
	"errors"
	"sync"
	"time"
)

var ErrTooManyAttempts = errors.New("too many wrong passwords, try again later")

// attempts counts the tries for each key, and refuses more than max of them until
// some time has passed since the last. Each is counted before it is checked, so
// many at once do not get through.
type attempts struct {
	sync.Mutex
	max   int
	wait  time.Duration
	byKey map[string]attempt
}

type attempt struct {
	count int
	last  time.Time
}

func newAttempts(max int, wait time.Duration) *attempts {
	return &attempts{max: max, wait: wait, byKey: map[string]attempt{}}
}

func (a *attempts) allow(key string) bool {
	a.Lock()
	defer a.Unlock()
	now := time.Now()
	if len(a.byKey) > 10000 {
		for k, v := range a.byKey {
			if now.Sub(v.last) > a.wait {
				delete(a.byKey, k)
			}
		}
	}
	current := a.byKey[key]
	if now.Sub(current.last) > a.wait {
		current.count = 0
	}
	if current.count >= a.max {
		return false
	}
	a.byKey[key] = attempt{count: current.count + 1, last: now}
	return true
}

func (a *attempts) succeeded(key string) {
	a.Lock()
	defer a.Unlock()
	delete(a.byKey, key)
}
