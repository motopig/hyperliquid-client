package utils

import "time"

// milliseconds returns the current time in milliseconds since the Unix epoch.
func Milliseconds() int64 {
	return time.Now().UnixNano() / int64(time.Millisecond)
}

func Seconds() int64 {
	return Milliseconds() / 1000
}

// microseconds returns the current time in microseconds since the Unix epoch.
func Microseconds() int64 {
	return time.Now().UnixNano() / int64(time.Microsecond)
}
