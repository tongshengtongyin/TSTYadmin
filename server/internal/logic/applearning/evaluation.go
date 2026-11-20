package applearning

func calculateStars(score int) int {
	if score >= 90 {
		return 3
	}
	if score >= 80 {
		return 2
	}
	if score >= 60 {
		return 1
	}
	return 0
}

func isPassed(score int, minScoreToPass int) bool {
	return score >= minScoreToPass
}

func determineNewStatus(currentStatus string, score int) string {
	if score >= 60 {
		if currentStatus == "" || currentStatus == "locked" || currentStatus == "unlocked" {
			if score == 100 {
				return "perfect"
			}
			return "completed"
		}
		if currentStatus == "completed" && score == 100 {
			return "perfect"
		}
		return currentStatus
	}
	if currentStatus == "" || currentStatus == "locked" {
		return "unlocked"
	}
	return currentStatus
}
