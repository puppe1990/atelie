package factory

func PiecesPerDay(workSeconds, secondsPerPiece int) int {
	if secondsPerPiece <= 0 {
		return 0
	}
	return workSeconds / secondsPerPiece
}
