package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func containsDigit(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func validPhone(phone string) bool {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return false
	}
	for _, r := range phone {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return len(phone) >= 10 && len(phone) <= 15
}

func parseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", strings.TrimSpace(dateStr))
}

func monthKey(dateStr string) (string, error) {
	t, err := parseDate(dateStr)
	if err != nil {
		return "", err
	}
	return t.Format("2006-01"), nil
}

func isValidHour(hour int) bool {
	return hour >= 8 && hour <= 21
}

func currentTimestamp() string {
	return time.Now().Format("2006-01-02T15:04:05")
}

func rupiah(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	parts := []string{}
	for {
		if n < 1000 {
			parts = append([]string{strconv.Itoa(n)}, parts...)
			break
		}
		rem := n % 1000
		parts = append([]string{fmt.Sprintf("%03d", rem)}, parts...)
		n /= 1000
	}
	res := strings.Join(parts, ".")
	if neg {
		res = "-" + res
	}
	return "Rp" + res
}

func inclusiveHours(startHour, duration int) []int {
	res := make([]int, 0, duration)
	for i := 0; i < duration; i++ {
		res = append(res, startHour+i)
	}
	return res
}
