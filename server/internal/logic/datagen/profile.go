package datagen

import (
	"math/rand"
)

type LearningProfile struct {
	Ability           float64
	Stability         float64
	PreferredTimeSlot int
	Pace              float64
	Activity          float64
}

func generateProfile(childId uint64) *LearningProfile {
	r := rand.New(rand.NewSource(int64(childId * 12345)))

	return &LearningProfile{
		Ability:           0.3 + r.Float64()*0.7,
		Stability:         0.4 + r.Float64()*0.6,
		PreferredTimeSlot: r.Intn(3),
		Pace:              0.5 + r.Float64()*1.5,
		Activity:          0.5 + r.Float64()*0.5,
	}
}
