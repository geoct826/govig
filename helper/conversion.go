package helper

import "strconv"

func Atoi32(s string) int32 {
	i, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0
	}
	return int32(i)
}

func Itoa32(i int32) string {
	return strconv.Itoa(int(i))
}
