package partials

import (
	"testing"

	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/stretchr/testify/assert"
)

func testUser(id uint64, username string) *database.User {
	return &database.User{UserData: database.UserData{Model: database.Model{ID: id}, Username: username}}
}

func TestCurrentUserFirst(t *testing.T) {
	current := testUser(2, "piet")
	users := []*database.User{
		testUser(3, "aap"),
		current,
		testUser(1, "noot"),
	}

	ordered := currentUserFirst(users, current)

	assert.Equal(t, []*database.User{current, users[0], users[2]}, ordered)
	assert.Equal(t, []*database.User{users[0], users[1], users[2]}, users, "input should not be modified")
}

func TestCurrentUserFirstWithoutCurrentUser(t *testing.T) {
	users := []*database.User{
		testUser(3, "piet"),
		testUser(1, "noot"),
		testUser(2, "aap"),
	}

	ordered := currentUserFirst(users, testUser(4, "unknown"))

	assert.Equal(t, []*database.User{users[2], users[1], users[0]}, ordered)
}
