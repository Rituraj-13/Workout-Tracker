package store

import (
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v4/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("pgx", "host=localhost user=postgres password=postgres dbname=postgres port=5433 sslmode=disable")
	if err != nil {
		t.Fatalf("Opening test db: %v", err)
	}
	err = Migrate(db, "../../migrations/")
	if err != nil {
		t.Fatalf("Migrating test db error: %v", err)
	}

	_, err = db.Exec(`TRUNCATE workouts, workout_entries CASCADE`)
	if err != nil {
		t.Fatalf("Truncate table error: %v", err)
	}
	return db
}

func TestCreateWorkout(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	store := NewPostgresWorkoutStore(db)

	// * Table driven tests => We are defining multiple test cases in a single test function and we are running those test cases in a loop. This is a common pattern in Go testing and it allows us to easily add new test cases by simply adding new entries to the slice of structs without having to write separate test functions for each case.
	
	tests := []struct { // ? Slice of the struct => [{struct1}, {struct2}]
		// Fields identifying what the struct is
		name    string
		workout *Workout
		wantErr bool
	}{
		// Fills in those fields
		{
			name: "Valid Workout",
			workout: &Workout{
				Title:           "Morning Cardio",
				Description:     "30 minutes of running and cycling",
				DurationMinutes: 30,
				CaloriesBurned:  300,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "Running",
						Sets:         1,
						Reps:         IntPtr(10),
						Weight:       Float64Ptr(135.5),
						Notes:        "Felt great!",
						OrderIndex:   1,
					},
				},
			},
			wantErr: false, // It means that we are expecting this test case to pass without any error
		},
		{
			name: "Workout with Invalid Entries",
			workout: &Workout{
				Title:           "Evening Strength",
				Description:     "Weight lifting session",
				DurationMinutes: 45,
				CaloriesBurned:  400,
				Entries: []WorkoutEntry{
					{
						ExerciseName: "Bench Press",
						Sets:         3,
						Reps:         IntPtr(8),
						Notes:        "Struggled on the last set",
						OrderIndex:   1,
					},
					{
						ExerciseName:    "Squats",
						Sets:            3,
						Reps:            IntPtr(10),
						DurationSeconds: IntPtr(60),
						Weight:          Float64Ptr(185.0),
						Notes:           "Felt strong",
						OrderIndex:      2,
					},
				},
			},
			wantErr: true,  // It means that we are expecting this test case to fail with an error because reps and DurationSeconds cannot be both non-null as per our validation rules
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createdWorkout, err := store.CreateWorkout(tt.workout)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			// assert.NotNil(t, createdWorkout)
			assert.Equal(t, tt.workout.Title, createdWorkout.Title)
			assert.Equal(t, tt.workout.Description, createdWorkout.Description)
			assert.Equal(t, tt.workout.DurationMinutes, createdWorkout.DurationMinutes)
			assert.Equal(t, tt.workout.CaloriesBurned, createdWorkout.CaloriesBurned)
			assert.Len(t, createdWorkout.Entries, len(tt.workout.Entries))

			retrievedWorkout, err := store.GetWorkoutById(int64(createdWorkout.ID))
			require.NoError(t, err)
			assert.Equal(t, createdWorkout.ID, retrievedWorkout.ID)
			assert.Equal(t, createdWorkout.Title, retrievedWorkout.Title)
			assert.Equal(t, createdWorkout.Description, retrievedWorkout.Description)
			assert.Equal(t, createdWorkout.DurationMinutes, retrievedWorkout.DurationMinutes)
			assert.Equal(t, createdWorkout.CaloriesBurned, retrievedWorkout.CaloriesBurned)
			assert.Len(t, retrievedWorkout.Entries, len(tt.workout.Entries))

			for i, entry := range tt.workout.Entries {
				assert.Equal(t, entry.ExerciseName, retrievedWorkout.Entries[i].ExerciseName)
				assert.Equal(t, entry.Sets, retrievedWorkout.Entries[i].Sets)
				assert.Equal(t, entry.Reps, retrievedWorkout.Entries[i].Reps)
				assert.Equal(t, entry.Weight, retrievedWorkout.Entries[i].Weight)
				assert.Equal(t, entry.Notes, retrievedWorkout.Entries[i].Notes)
				assert.Equal(t, entry.OrderIndex, retrievedWorkout .Entries[i].OrderIndex)
			}
		})
	}
}

func IntPtr(i int) *int {
	return &i
}

func Float64Ptr(f float64) *float64 {
	return &f
}
