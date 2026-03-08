package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Task 任务结构体
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TaskStore 任务存储
type TaskStore struct {
	tasks  map[int]*Task
	nextID int
	mu     sync.RWMutex
}

var store = &TaskStore{
	tasks:  make(map[int]*Task),
	nextID: 1,
}

// 初始化一些示例数据
func init() {
	store.createTask(&Task{
		Title:       "完成API文档",
		Description: "编写完整的API测试文档",
		Status:      "pending",
		Priority:    "high",
	})
	store.createTask(&Task{
		Title:       "前端页面开发",
		Description: "开发任务管理前端界面",
		Status:      "in_progress",
		Priority:    "medium",
	})
}

func (s *TaskStore) createTask(task *Task) *Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	task.ID = s.nextID
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()
	if task.Status == "" {
		task.Status = "pending"
	}
	if task.Priority == "" {
		task.Priority = "medium"
	}
	s.tasks[task.ID] = task
	s.nextID++
	return task
}

func (s *TaskStore) getAllTasks() []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]*Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

func (s *TaskStore) getTask(id int) (*Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, exists := s.tasks[id]
	return task, exists
}

func (s *TaskStore) updateTask(id int, updates *Task) (*Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task, exists := s.tasks[id]
	if !exists {
		return nil, false
	}
	if updates.Title != "" {
		task.Title = updates.Title
	}
	if updates.Description != "" {
		task.Description = updates.Description
	}
	if updates.Status != "" {
		task.Status = updates.Status
	}
	if updates.Priority != "" {
		task.Priority = updates.Priority
	}
	task.UpdatedAt = time.Now()
	return task, true
}

func (s *TaskStore) deleteTask(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.tasks[id]
	if exists {
		delete(s.tasks, id)
		return true
	}
	return false
}

// CORS 中间件
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// JSON 响应辅助函数
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// 处理器函数

// 获取所有任务
func getTasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	tasks := store.getAllTasks()
	respondJSON(w, http.StatusOK, tasks)
}

// 创建任务
func createTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var task Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if task.Title == "" {
		respondError(w, http.StatusBadRequest, "Title is required")
		return
	}

	newTask := store.createTask(&task)
	respondJSON(w, http.StatusCreated, newTask)
}

// 获取单个任务
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	task, exists := store.getTask(id)
	if !exists {
		respondError(w, http.StatusNotFound, "Task not found")
		return
	}

	respondJSON(w, http.StatusOK, task)
}

// 更新任务
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	var updates Task
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	task, exists := store.updateTask(id, &updates)
	if !exists {
		respondError(w, http.StatusNotFound, "Task not found")
		return
	}

	respondJSON(w, http.StatusOK, task)
}

// 删除任务
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	if !store.deleteTask(id) {
		respondError(w, http.StatusNotFound, "Task not found")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Task deleted successfully"})
}

// 任务路由分发
func tasksRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	case path == "/api/tasks":
		if r.Method == http.MethodGet {
			getTasksHandler(w, r)
		} else if r.Method == http.MethodPost {
			createTaskHandler(w, r)
		} else {
			respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	case strings.HasPrefix(path, "/api/tasks/"):
		if r.Method == http.MethodGet {
			getTaskHandler(w, r)
		} else if r.Method == http.MethodPut {
			updateTaskHandler(w, r)
		} else if r.Method == http.MethodDelete {
			deleteTaskHandler(w, r)
		} else {
			respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	default:
		respondError(w, http.StatusNotFound, "Not found")
	}
}

// 健康检查
func healthHandler(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":    "ok",
		"service":   "task-manager",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func main() {
	// 注册路由
	http.HandleFunc("/api/tasks", corsMiddleware(tasksRouter))
	http.HandleFunc("/api/tasks/", corsMiddleware(tasksRouter))
	http.HandleFunc("/api/health", corsMiddleware(healthHandler))

	port := "8080"
	fmt.Printf("🚀 Task Manager API Server starting on http://localhost:%s\n", port)
	fmt.Printf("📋 API Endpoints:\n")
	fmt.Printf("   GET    /api/tasks     - 获取所有任务\n")
	fmt.Printf("   POST   /api/tasks     - 创建任务\n")
	fmt.Printf("   GET    /api/tasks/{id} - 获取单个任务\n")
	fmt.Printf("   PUT    /api/tasks/{id} - 更新任务\n")
	fmt.Printf("   DELETE /api/tasks/{id} - 删除任务\n")
	fmt.Printf("   GET    /api/health    - 健康检查\n")

	log.Fatal(http.ListenAndServe(":"+port, nil))
}
