package app

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/jovandeginste/workout-tracker/v2/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEquipmentUpdateHandler_IgnoresForeignPrimaryKey covers #957: the equipment
// edit endpoint binds into the loaded model, which must not be able to move the
// update to another user's row.
func TestEquipmentUpdateHandler_IgnoresForeignPrimaryKey(t *testing.T) {
	a := configuredApp(t)

	attacker := createUserWithProfile(t, a, "attacker")
	victim := createUserWithProfile(t, a, "victim")

	own := &database.Equipment{Name: "attacker-gear", UserID: attacker.ID}
	require.NoError(t, own.Save(a.db))

	foreign := &database.Equipment{Name: "victim-gear", UserID: victim.ID}
	require.NoError(t, foreign.Save(a.db))

	body := fmt.Sprintf(`{"ID":%d,"userID":%d,"name":"attacker-gear-renamed"}`, foreign.ID, victim.ID)

	rec := postJSONAs(t, a, attacker, a.Reverse("equipment-update", strconv.FormatUint(own.ID, 10)), body)
	require.Equal(t, http.StatusFound, rec.Code)

	var got database.Equipment
	require.NoError(t, a.db.First(&got, foreign.ID).Error)

	assert.Equal(t, victim.ID, got.UserID, "foreign equipment must keep its owner")
	assert.Equal(t, "victim-gear", got.Name, "foreign equipment must keep its name")

	var updated database.Equipment
	require.NoError(t, a.db.First(&updated, own.ID).Error)
	assert.Equal(t, "attacker-gear-renamed", updated.Name, "the caller's own equipment is still updated")
}

// TestAddEquipmentHandler_IgnoresForeignPrimaryKey covers #957: the equipment
// create endpoint must never bind a foreign primary key and update that row.
func TestAddEquipmentHandler_IgnoresForeignPrimaryKey(t *testing.T) {
	a := configuredApp(t)

	attacker := createUserWithProfile(t, a, "attacker")
	victim := createUserWithProfile(t, a, "victim")

	foreign := &database.Equipment{Name: "victim-gear", UserID: victim.ID}
	require.NoError(t, foreign.Save(a.db))

	body := fmt.Sprintf(`{"ID":%d,"userID":%d,"name":"attacker-gear"}`, foreign.ID, victim.ID)

	rec := postJSONAs(t, a, attacker, a.Reverse("equipment-create"), body)
	require.Equal(t, http.StatusFound, rec.Code)

	var got database.Equipment
	require.NoError(t, a.db.First(&got, foreign.ID).Error)

	assert.Equal(t, victim.ID, got.UserID, "foreign equipment must keep its owner")
	assert.Equal(t, "victim-gear", got.Name, "foreign equipment must keep its name")

	var own database.Equipment
	require.NoError(t, a.db.Where("user_id = ?", attacker.ID).First(&own).Error)
	assert.Equal(t, "attacker-gear", own.Name, "the caller still creates their own equipment")
}
