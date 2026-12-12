package usecase

import (
	"errors"
	"strings"
	"time"
	"unicode"
)

var ErrInvalidZodiac = errors.New("не удалось распознать знак зодиака или дату")

var zodiacMap = map[string]string{
	"овен":     "Овен",
	"телец":    "Телец",
	"близнецы": "Близнецы",
	"рак":      "Рак",
	"лев":      "Лев",
	"дева":     "Дева",
	"весы":     "Весы",
	"скорпион": "Скорпион",
	"стрелец":  "Стрелец",
	"козерог":  "Козерог",
	"водолей":  "Водолей",
	"рыбы":     "Рыбы",
}

func parseZodiac(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ErrInvalidZodiac
	}

	// 1. Пробуем распарсить как дату
	if sign, ok := tryParseDateToZodiac(trimmed); ok {
		return sign, nil
	}

	// 2. Очищаем строку от пробелов, цифр и спецсимволов
	cleaned := cleanLetters(trimmed)
	if cleaned == "" {
		return "", ErrInvalidZodiac
	}

	// 3. Точное совпадение в мапе ("ЛеВ" -> "Лев")
	if canonical, ok := zodiacMap[cleaned]; ok {
		return canonical, nil
	}

	// 4. Нечеткий поиск для опечаток и дублей букв ("Л ее В" -> "Лев")
	bestMatch := ""
	minDist := 999

	for key, canonical := range zodiacMap {
		dist := levenshtein(cleaned, key)
		if dist < minDist {
			minDist = dist
			bestMatch = canonical
		}
	}

	maxAllowedDist := 2
	if len([]rune(bestMatch)) <= 4 {
		maxAllowedDist = 1
	}

	if minDist <= maxAllowedDist {
		return bestMatch, nil
	}

	return "", ErrInvalidZodiac
}

func tryParseDateToZodiac(input string) (string, bool) {
	formats := []string{
		"02.01.2006", // 15.08.1995
		"2006-01-02", // 1995-08-15
		"02/01/2006", // 15/08/1995
		"02.01",      // 15.08 (без года)
	}

	for _, layout := range formats {
		if t, err := time.Parse(layout, input); err == nil {
			return zodiacFromDate(t), true
		}
	}
	return "", false
}

func zodiacFromDate(date time.Time) string {
	md := int(date.Month())*100 + date.Day()

	switch {
	case md >= 321 && md <= 419:
		return "Овен"
	case md >= 420 && md <= 520:
		return "Телец"
	case md >= 521 && md <= 620:
		return "Близнецы"
	case md >= 621 && md <= 722:
		return "Рак"
	case md >= 723 && md <= 822:
		return "Лев"
	case md >= 823 && md <= 922:
		return "Дева"
	case md >= 923 && md <= 1022:
		return "Весы"
	case md >= 1023 && md <= 1121:
		return "Скорпион"
	case md >= 1122 && md <= 1221:
		return "Стрелец"
	case md >= 120 && md <= 218:
		return "Водолей"
	case md >= 219 && md <= 320:
		return "Рыбы"
	default:
		return "Козерог"
	}
}

func cleanLetters(input string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(input) {
		if r == 'ё' {
			r = 'е'
		}
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func levenshtein(s1, s2 string) int {
	r1, r2 := []rune(s1), []rune(s2)
	n, m := len(r1), len(r2)
	if n == 0 {
		return m
	}
	if m == 0 {
		return n
	}

	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
		dp[i][0] = i
	}
	for j := 0; j <= m; j++ {
		dp[0][j] = j
	}

	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			cost := 0
			if r1[i-1] != r2[j-1] {
				cost = 1
			}
			dp[i][j] = min(
				dp[i-1][j]+1,
				dp[i][j-1]+1,
				dp[i-1][j-1]+cost,
			)
		}
	}
	return dp[n][m]
}
