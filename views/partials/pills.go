package partials

import (
	"cmp"
	"slices"

	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
)

// RadioPillOption is one option in a RadioPillGroup.
type RadioPillOption struct {
	Value    string // The value submitted with the form
	LabelKey string // The i18n key for the visible label
	Checked  bool   // Whether this option is selected
}

// currentUserFirst returns the users sorted by username, with the current user
// first. The input slice is not modified.
func currentUserFirst(users []*database.User, current *database.User) []*database.User {
	return slices.SortedFunc(slices.Values(users), func(a, b *database.User) int {
		if aCurrent, bCurrent := a.ID == current.ID, b.ID == current.ID; aCurrent != bCurrent {
			if aCurrent {
				return -1
			}

			return 1
		}

		return cmp.Or(cmp.Compare(a.Username, b.Username), cmp.Compare(a.ID, b.ID))
	})
}

// userPillClass marks the current user's pill with an amber halo.
func userPillClass(user, current *database.User) string {
	if user.ID == current.ID {
		return "pill-compact current-user"
	}

	return "pill-compact"
}
