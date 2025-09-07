package day2day

type Day interface {
	ParseAndSolve(fileName string, part string) (string, error)
}

func PositiveMod(a, b int) int {
	r := a % b
	if r < 0 {
		r += Abs(b)
	}
	return r
}

func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
