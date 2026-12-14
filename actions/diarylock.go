package actions

import (
	"errors"
	"net/url"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/web"

	"app/models"
)

// The diary stays open this long after it was last read, then asks for the PIN again.
const DiaryUnlockFor = 10 * time.Minute

const diaryUnlockedAt = "diary.unlocked_at"

// DiaryLocked reports whether the person has a diary PIN and hasn't entered it lately.
func DiaryLocked(r *web.Request) bool {
	if models.CurrentUser(r).DiaryPin == nil {
		return false
	}
	at, ok := r.Session().Value[int64](diaryUnlockedAt)

	return !ok || date.Now(r).Sub(time.Unix(at, 0)) > DiaryUnlockFor
}

// UnlockDiary keeps the diary open for another DiaryUnlockFor.
func UnlockDiary(r *web.Request) {
	r.Session().Put(diaryUnlockedAt, date.Now(r).Unix())
}

func LockDiary(r *web.Request) {
	r.Session().Forget(diaryUnlockedAt)
}

// RequireDiaryUnlock sends a locked diary to the PIN screen, and keeps an open one open while it's used.
func RequireDiaryUnlock(r *web.Request, next web.Next) *web.Response {
	if DiaryLocked(r) {
		target := "/together/diary"
		if r.Method == "GET" {
			target = r.URL.RequestURI()
		}
		return web.Redirect("/together/diary/unlock?next=" + url.QueryEscape(target))
	}
	if models.CurrentUser(r).DiaryPin != nil {
		UnlockDiary(r)
	}

	return next(r)
}

const (
	diaryFailures   = "diary.failures"
	diaryLockedOut  = "diary.locked_out_until"
	diaryMaxGuesses = 5
	diaryLockOutFor = 5 * time.Minute
)

// ErrDiaryPinWrong and ErrDiaryLockedOut explain a refused PIN to the person.
var (
	ErrDiaryPinWrong  = errors.New("That PIN isn't right.")
	ErrDiaryLockedOut = errors.New("Too many tries. Wait a few minutes and try again.")
)

// CheckDiaryPin compares a PIN with the person's own. A few wrong guesses in a row pause
// every PIN check for a few minutes, so the PIN can't simply be guessed.
func CheckDiaryPin(r *web.Request, pin string) error {
	user := models.CurrentUser(r)
	now := date.Now(r)
	if until, ok := r.Session().Value[int64](diaryLockedOut); ok && now.Unix() < until {
		return ErrDiaryLockedOut
	}
	if user.DiaryPin == nil || pin == "" || !hash.Check(pin, *user.DiaryPin) {
		failures, _ := r.Session().Value[int](diaryFailures)
		failures++
		if failures >= diaryMaxGuesses {
			r.Session().Put(diaryLockedOut, now.Add(diaryLockOutFor).Unix())
			r.Session().Forget(diaryFailures)
			return ErrDiaryLockedOut
		}
		r.Session().Put(diaryFailures, failures)
		return ErrDiaryPinWrong
	}
	r.Session().Forget(diaryFailures)
	r.Session().Forget(diaryLockedOut)

	return nil
}

// RecordDiaryGuess counts a wrong account password, given in place of a PIN, towards the
// same limit as wrong PINs. It reports whether guessing is paused.
func RecordDiaryGuess(r *web.Request) error {
	return CheckDiaryPin(r, "")
}

// DiaryGuessingPaused reports whether too many wrong guesses have paused PIN checks.
func DiaryGuessingPaused(r *web.Request) bool {
	until, ok := r.Session().Value[int64](diaryLockedOut)

	return ok && date.Now(r).Unix() < until
}
