package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormate = "20060102"

// Создаем обработчик
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	// Разрешаем только GET или POST
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Парсим форму (для POST)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	if dateStr == "" {
		http.Error(w, "missing date parameter", http.StatusBadRequest)
		return
	}

	// Если now не указан-берем сегодня
	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormate, nowStr)
		if err != nil {
			http.Error(w, "invalid now format", http.StatusBadRequest)
			return
		}
	}
	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(next))
}

// NextDate вычисляет следующую дату выполнения задач
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("empty repeat rule")
	}

	// Преобразуем дату начала
	date, err := time.Parse(dateFormate, dstart)
	if err != nil {
		return "", errors.New("invalid dstart date")
	}

	parts := strings.Split(repeat, " ")

	// Правило для выполнения задач ежегодно
	if repeat == "y" {
		for {
			date = date.AddDate(1, 0, 0)
			if date.After(now) {
				return date.Format(dateFormate), nil
			}
		}
	}

	// Правило для переноса задача на указанное число дней
	if parts[0] == "d" {
		if len(parts) != 2 {
			return "", errors.New("invalid d rule format")
		}

		n, err := strconv.Atoi(parts[1])
		if err != nil || n <= 0 || n > 400 {
			return "", errors.New("invalid d interval")
		}

		for {
			date = date.AddDate(0, 0, n)
			if date.After(now) {
				return date.Format(dateFormate), nil
			}
		}
	}
	return "", errors.New("unsupported repeat format")
}
