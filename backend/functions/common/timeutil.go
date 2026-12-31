package common

import (
	"time"
)

// window mengembalikan jumlah pemakaian dan sisa waktu jendela 1 jam yang aktif.
// windowOf menghitung pemakaian dalam jendela waktu d yang sedang aktif.
// Mengembalikan jumlah pemakaian dan sisa waktu jendela; (0, 0) jika sudah berlalu.
func WindowOf(count int, since string, d time.Duration) (int, time.Duration) {
	t, err := time.Parse(time.RFC3339Nano, since)
	if err != nil || time.Since(t) >= d {
		return 0, 0
	}
	return count, d - time.Since(t)
}

func SecondsUntil(value string) int {
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || time.Until(t) <= 0 {
		return 0
	}
	return int(time.Until(t).Seconds()) + 1
}
