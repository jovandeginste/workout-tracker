package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWorkoutType_String(t *testing.T) {
	assert.Equal(t, "running", WorkoutTypeRunning.String())
	assert.Equal(t, "cycling", WorkoutTypeCycling.String())
	assert.Equal(t, "walking", WorkoutTypeWalking.String())
}

func TestWorkoutType_IsDistance(t *testing.T) {
	assert.True(t, WorkoutTypeRunning.IsDistance())
	assert.True(t, WorkoutTypeCycling.IsDistance())
	assert.True(t, WorkoutTypeWalking.IsDistance())
	assert.True(t, WorkoutTypeSailing.IsDistance())

	assert.False(t, WorkoutTypeAutoDetect.IsDistance())
}

func TestWorkoutType_Collections(t *testing.T) {
	for _, wt := range []WorkoutType{WorkoutTypeRunning, WorkoutTypeCycling, WorkoutTypeWalking} {
		assert.Contains(t, WorkoutTypes(), wt)
		assert.Contains(t, DistanceWorkoutTypes(), wt)
	}
}

func TestWorkoutType_SnowboardingSkiing(t *testing.T) {
	assert.False(t, WorkoutTypeSnowboarding.AreClimbsRelevant())
	assert.False(t, WorkoutTypeSkiing.AreClimbsRelevant())
	assert.True(t, WorkoutTypeSnowboarding.AreDescentsRelevant())
	assert.True(t, WorkoutTypeSkiing.AreDescentsRelevant())
	assert.True(t, WorkoutTypeCycling.AreClimbsRelevant() && WorkoutTypeCycling.AreDescentsRelevant())
	assert.True(t, WorkoutTypeSnowboarding.MaxDeltaMeter() > 100)
	assert.True(t, WorkoutTypeSkiing.MaxDeltaMeter() > 100)
	assert.Equal(t, 120.0, WorkoutTypeCycling.MaxDeltaMeter())
}

func TestWorkoutType_IsNautical(t *testing.T) {
	assert.True(t, WorkoutTypeSailing.IsNautical())
	assert.False(t, WorkoutTypeRunning.IsNautical())
	assert.False(t, WorkoutTypeCycling.IsNautical())
}

func TestWorkoutType_Custom(t *testing.T) {
	custom := CustomWorkoutType("alpine climbing")

	assert.True(t, custom.IsCustom())
	assert.False(t, custom.IsBuiltIn())
	assert.Equal(t, "alpine climbing", custom.CustomTypeName())
	assert.True(t, custom.IsDistance())
	assert.True(t, custom.IsDuration())
	assert.True(t, custom.IsLocation())
	assert.True(t, custom.IsRepetition())
	assert.True(t, custom.IsWeight())
	assert.True(t, custom.AreClimbsRelevant())
	assert.True(t, custom.AreDescentsRelevant())
	assert.False(t, custom.IsNautical())
	assert.Equal(t, DefaultMaxDeltaMeter, custom.MaxDeltaMeter())

	// The stored label is preserved verbatim so the key matches the SQL
	// expression, including whitespace.
	spaced := CustomWorkoutType(" climbing ")
	assert.Equal(t, " climbing ", spaced.CustomTypeName())

	// A subtype label alone is not a type key.
	assert.False(t, AsWorkoutType("alpine climbing").IsCustom())
	assert.False(t, WorkoutTypeRunning.IsCustom())
	assert.True(t, WorkoutTypeRunning.IsBuiltIn())
	assert.False(t, WorkoutTypeAutoDetect.IsCustom())
	assert.False(t, WorkoutTypeAutoDetect.IsDuration())
}

func TestWorkoutType_CustomDoesNotCollideWithBuiltIn(t *testing.T) {
	custom := CustomWorkoutType("sailing")

	assert.NotEqual(t, WorkoutTypeSailing, custom)
	assert.True(t, custom.IsCustom())
	assert.False(t, custom.IsBuiltIn())
	assert.False(t, custom.IsNautical())
	assert.Equal(t, WorkoutTypeOther.MaxDeltaMeter(), custom.MaxDeltaMeter())
}

func TestWorkoutTypeExpressionFor(t *testing.T) {
	sqlite := workoutTypeExpressionFor("sqlite")
	assert.Contains(t, sqlite, "CONCAT('other:', custom_type)")
	assert.NotContains(t, sqlite, "CAST(")

	mysql := workoutTypeExpressionFor("mysql")
	assert.Contains(t, mysql, "CONCAT('other:', CAST(custom_type AS BINARY))")
	assert.Contains(t, mysql, "CAST(custom_type AS BINARY) <> ''")

	postgres := workoutTypeExpressionFor(postgresDialect)
	assert.Equal(t, sqlite, postgres)
}

func TestWorkoutTypeList_Sanitize(t *testing.T) {
	types := WorkoutTypeList{WorkoutTypeRunning, WorkoutTypeCycling, WorkoutTypeRunning, "invalid", WorkoutTypeAutoDetect, WorkoutTypeAutoDetect}

	types.Sanitize()

	assert.Equal(t, WorkoutTypeList{WorkoutTypeRunning, WorkoutTypeCycling, WorkoutTypeAutoDetect}, types)
}

func TestWorkoutTypeList_SanitizeEmpty(t *testing.T) {
	var types WorkoutTypeList

	types.Sanitize()

	assert.Empty(t, types)
}

func TestWorkoutTypeList_Has(t *testing.T) {
	types := WorkoutTypeList{WorkoutTypeRunning, WorkoutTypeCycling}

	assert.True(t, types.Has(WorkoutTypeRunning))
	assert.False(t, types.Has(WorkoutTypeSwimming))
}
