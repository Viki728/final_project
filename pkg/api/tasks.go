package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"final_project/pkg/db"
)

// Список задач
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, TasksResp{
		Tasks: tasks,
	})
}

// Хендлеры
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
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// updateTaskHandler-обработчик PUT
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// JSON parse
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Проверка ID
	if task.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if _, err := strconv.Atoi(task.ID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Проверка title
	if strings.TrimSpace(task.Title) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Проверка даты
	if _, err := time.Parse(dateFormate, task.Date); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Проверка repeat
	if task.Repeat != "" {
		if !strings.HasPrefix(task.Repeat, "d ") &&
			!strings.HasPrefix(task.Repeat, "w ") &&
			!strings.HasPrefix(task.Repeat, "m ") {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}
	}

	// Коррекция даты
	if err := checkTaskDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Обновление
	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Успешно
	writeJSON(w, http.StatusOK, map[string]any{})
}

// addTaskHandler-обработчик POST
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// Десериализация JSON
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Проверка title
	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Проверка и корректировка даты
	if err := checkTaskDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Добавление в БД
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	// Ответ
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

// Проверка даты задачи
func checkTaskDate(task *db.Task) error {
	now := time.Now()
	todayStr := now.Format(dateFormate)
	today, _ := time.Parse(dateFormate, todayStr)

	// Если даты нет-ставим сегодня
	if task.Date == "" {
		task.Date = todayStr
	}

	// Парсим дату
	dt, err := time.Parse(dateFormate, task.Date)
	if err != nil {
		return err
	}

	// Если повторение указано-валидируем правилом NextDate
	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil { // неправильный формат repeat
			return err
		}
	}

	// Если дата будущая-ничего не меняем
	if dt.After(today) {
		return nil
	}

	// Если дата сегодняшняя-ничего не меняем
	if dt.Equal(today) {
		return nil
	}

	// Если дата меньше сегодняшней

	// Нет repeat-ставим сегодня
	if task.Repeat == "" {
		task.Date = todayStr
		return nil
	}

	// Есть repeat-ставим next
	task.Date = next
	return nil
}

// JSON helper
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, `{"error":"failed to encode json"}`, http.StatusInternalServerError)
	}
}

// POST /api/task/done
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Получаем задачу
	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
	}

	now := time.Now()

	// Если repeat пуст — задача одноразовая - удаляем
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}

	// Иначе периодическая - считаем новую дату
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	// Обновляем только колонку date
	if err := db.UpdateDate(next, id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}

// DELETE /api/task
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}
