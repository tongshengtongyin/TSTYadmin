package datagen

import (
	"math"
	"math/rand"
	"time"
)

func gaussianRandom(r *rand.Rand, mean, stdDev float64) float64 {
	u1 := r.Float64()
	u2 := r.Float64()
	if u1 < 1e-10 {
		u1 = 1e-10
	}
	z := math.Sqrt(-2*math.Log(u1)) * math.Cos(2*math.Pi*u2)
	return mean + stdDev*z
}

func generateScore(r *rand.Rand, profile *LearningProfile) int {
	mean := 60 + profile.Ability*30
	stdDev := 3.5 + (1-profile.Stability)*9
	score := math.Round(gaussianRandom(r, mean, stdDev))
	return clamp(int(score), 0, 100)
}

func generateStars(score int) int {
	if score >= 85 {
		return 3
	}
	if score >= 75 {
		return 2
	}
	if score >= 60 {
		return 1
	}
	return 0
}

func isHoliday(date time.Time) bool {
	month := date.Month()
	if month == 1 && date.Day() >= 15 {
		return true
	}
	if month == 2 {
		return true
	}
	if month == 7 || month == 8 {
		return true
	}
	return false
}

func isWeekend(date time.Time) bool {
	return date.Weekday() == time.Saturday || date.Weekday() == time.Sunday
}

func generateLessonCount(r *rand.Rand, date time.Time) int {
	if isWeekend(date) || isHoliday(date) {
		return 3 + r.Intn(3)
	}
	return 2 + r.Intn(3)
}

func clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func generateDimensionScores(r *rand.Rand, profile *LearningProfile, overallScore int) (accuracy, fluency, tone, phone, integrity int) {
	variation := func(base int) int {
		delta := r.Intn(21) - 10
		return clamp(base+delta, 0, 100)
	}
	accuracy = variation(overallScore)
	fluency = variation(overallScore)
	tone = variation(overallScore)
	phone = variation(overallScore)
	integrity = variation(overallScore)
	return
}

func generateDurationSeconds(r *rand.Rand, profile *LearningProfile) int {
	base := 120 + r.Intn(180)
	return int(float64(base) * profile.Pace)
}
