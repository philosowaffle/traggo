package device

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/require"
)

func TestLoginLimiter_rejectsAfterMaxAttempts(t *testing.T) {
	dispose := fakeTime(test.Time("2018-06-30T18:30:00Z"))
	defer dispose()

	limiter := NewLoginLimiter(3, 15*time.Minute)
	require.NoError(t, limiter.Reserve("alice"))
	require.NoError(t, limiter.Reserve("alice"))
	require.NoError(t, limiter.Reserve("alice"))
	require.Equal(t, errTooManyAttempts, limiter.Reserve("alice"))
}

func TestLoginLimiter_windowElapsingAllowsAttemptsAgain(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	dispose := fakeTime(now)
	limiter := NewLoginLimiter(2, 15*time.Minute)
	require.NoError(t, limiter.Reserve("alice"))
	require.NoError(t, limiter.Reserve("alice"))
	require.Equal(t, errTooManyAttempts, limiter.Reserve("alice"))
	dispose()

	dispose = fakeTime(now.Add(15*time.Minute - time.Second))
	require.Equal(t, errTooManyAttempts, limiter.Reserve("alice"))
	dispose()

	dispose = fakeTime(now.Add(15 * time.Minute))
	defer dispose()
	require.NoError(t, limiter.Reserve("alice"))
}

func TestLoginLimiter_resetClearsAttempts(t *testing.T) {
	dispose := fakeTime(test.Time("2018-06-30T18:30:00Z"))
	defer dispose()

	limiter := NewLoginLimiter(2, 15*time.Minute)
	require.NoError(t, limiter.Reserve("alice"))
	require.NoError(t, limiter.Reserve("alice"))
	require.Equal(t, errTooManyAttempts, limiter.Reserve("alice"))

	limiter.Reset("alice")

	require.NoError(t, limiter.Reserve("alice"))
	require.NoError(t, limiter.Reserve("alice"))
}

func TestLoginLimiter_usernamesAreIndependent(t *testing.T) {
	dispose := fakeTime(test.Time("2018-06-30T18:30:00Z"))
	defer dispose()

	limiter := NewLoginLimiter(1, 15*time.Minute)
	require.NoError(t, limiter.Reserve("alice"))
	require.Equal(t, errTooManyAttempts, limiter.Reserve("alice"))
	require.NoError(t, limiter.Reserve("bob"))
}

func TestLoginLimiter_nilAndDisabledAreNoOps(t *testing.T) {
	var nilLimiter *LoginLimiter
	for i := 0; i < 10; i++ {
		require.NoError(t, nilLimiter.Reserve("alice"))
	}
	nilLimiter.Reset("alice")

	disabled := NewLoginLimiter(0, time.Minute)
	for i := 0; i < 10; i++ {
		require.NoError(t, disabled.Reserve("alice"))
	}

	negative := NewLoginLimiter(-1, time.Minute)
	for i := 0; i < 10; i++ {
		require.NoError(t, negative.Reserve("alice"))
	}
}

func TestLoginLimiter_prunesStaleEntries(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	dispose := fakeTime(now)
	limiter := NewLoginLimiter(3, time.Minute)
	require.NoError(t, limiter.Reserve("stale"))
	dispose()

	dispose = fakeTime(now.Add(2 * time.Minute))
	defer dispose()
	require.NoError(t, limiter.Reserve("fresh"))

	require.Len(t, limiter.entries, 1)
	require.Nil(t, limiter.entries["stale"])
	require.NotNil(t, limiter.entries["fresh"])
}

func TestLoginLimiter_concurrentReservesRespectLimit(t *testing.T) {
	dispose := fakeTime(test.Time("2018-06-30T18:30:00Z"))
	defer dispose()

	const max = 5
	limiter := NewLoginLimiter(max, 15*time.Minute)
	var wg sync.WaitGroup
	var allowed atomic.Int64
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if limiter.Reserve("alice") == nil {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	require.Equal(t, int64(max), allowed.Load())
}
