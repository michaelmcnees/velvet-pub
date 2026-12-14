package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// SelfCheckDueAfter is how long after a check the next one is due. Guidance says about once a month.
const SelfCheckDueAfter = 28 * 24 * time.Hour

// SelfCheckStatus is where someone stands with one kind of self-check.
type SelfCheckStatus struct {
	Kind        string     `json:"kind"`
	LastChecked *time.Time `json:"last_checked"`
	Remind      bool       `json:"remind"`
	Due         bool       `json:"due"`
}

// SelfCheckStatuses reports each kind of self-check for one person, in the order Velvet lists them.
func SelfCheckStatuses(ctx context.Context, userID int64) ([]SelfCheckStatus, error) {
	statuses, err := db.Select[SelfCheckStatus](ctx, `select k.kind,
			(select max(c.checked_on) from self_checks c where c.user_id = ? and c.kind = k.kind) as last_checked,
			exists (select 1 from self_check_reminders r where r.user_id = ? and r.kind = k.kind) as remind,
			false as due
		from (values ('breast', 1), ('testicular', 2)) as k(kind, position)
		order by k.position`, userID, userID)
	if err != nil {
		return nil, err
	}
	cutoff := date.Now(ctx).Add(-SelfCheckDueAfter)
	for i, status := range statuses {
		statuses[i].Due = status.Remind && (status.LastChecked == nil || !status.LastChecked.After(cutoff))
	}

	return statuses, nil
}
