package api

import (
	"encoding/json"
	"final_project/pkg/db"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Обработчик /api/task
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// getTaskHandler-обработчик GET
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "no id provided"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, task)
}

// updateTaskHandler-обработчик PUT
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// JSON parse
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "invalid JSON"})
		return
	}

	//Проверка ID
	if task.ID == "" {
		writeJSON(w, map[string]string{"error": "id is required"})
		return
	}
	if _, err := strconv.Atoi(task.ID); err != nil {
		writeJSON(w, map[string]string{"error": "invalid id"})
		return
	}

	//Проверка title
	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, map[string]string{"error": "title is required"})
		return
	}

	//Проверка даты
	if _, err := time.Parse(dateFormate, task.Date); err != nil {
		writeJSON(w, map[string]string{"error": "invalid date"})
		return
	}

	//Проверка repeat
	if task.Repeat != "" {
		if !strings.HasPrefix(task.Repeat, "d ") &&
			!strings.HasPrefix(task.Repeat, "w ") &&
			!strings.HasPrefix(task.Repeat, "m ") {
			writeJSON(w, map[string]string{"error": "invalid repeat"})
			return
		}
	}

	//Коррекция даты
	if err := checkTaskDate(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	//Обновление
	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	//Успешно
	writeJSON(w, map[string]any{})
}

// addTaskHandler-обработчик POST
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	//Десериализация JSON
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, map[string]string{"error": "invalid JSON"})
		return
	}

	//Проверка title
	if task.Title == "" {
		writeJSON(w, map[string]string{"error": "title is required"})
		return
	}

	//Проверка и корректировка даты
	if err := checkTaskDate(&task); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	//Добавление в БД
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	//Ответ
	writeJSON(w, map[string]any{"id": id})
}

// Проверка даты задачи
func checkTaskDate(task *db.Task) error {
	now := time.Now()
	todayStr := now.Format(dateFormate)
	today, _ := time.Parse(dateFormate, todayStr)

	//Если даты нет-ставим сегодня
	if task.Date == "" {
		task.Date = todayStr
	}

	//Парсим дату
	dt, err := time.Parse(dateFormate, task.Date)
	if err != nil {
		return err
	}

	//Если повторение указано-валидируем правилом NextDate
	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil { // неправильный формат repeat
			return err
		}
	}

	//Если дата меньше сегодняшней
	if dt.Before(today) {
		//прошлая дата
		if task.Repeat == "" {
			//правило отсутствует-ставим сегодня
			task.Date = todayStr
		} else {
			//правило есть-берем next
			task.Date = next
		}
	} else if dt.After(today) {
		//будущую дату не меняем
	} else {
		//сегодняшнюю дату не меняем
	}

	return nil
}

// JSON helper
func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(data)
}

// POST /api/task/done
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, map[string]string{"error": "method not allowed"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "no id provided"})
		return
	}

	// Получаем задачу
	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, map[string]string{"error": "task not found"})
		return
	}

	now := time.Now()

	// Если repeat пуст — задача одноразовая - удаляем
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{})
		return
	}

	// Иначе периодическая - считаем новую дату
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	// Обновляем только колонку date
	if err := db.UpdateDate(next, id); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]any{})
}

// DELETE /api/task
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, map[string]string{"error": "method not allowed"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, map[string]string{"error": "no id provided"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]any{})
}
