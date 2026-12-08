package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const fileName = "tasks.json"

const (
	StatusTodo       = "todo"
	StatusInProgress = "in-progress"
	StatusDone       = "done"
)

// Task representa la estructura de una tarea almacenada en el archivo JSON.
type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	var err error
	switch command {
	case "add":
		if len(os.Args) < 3 {
			err = errors.New(`uso incorrecto: debes proporcionar una descripcion. Ejemplo: task-cli add "Comprar comida"`)
		} else {
			description := strings.TrimSpace(strings.Join(os.Args[2:], " "))
			err = addTask(description)
		}

	case "update":
		if len(os.Args) < 4 {
			err = errors.New(`uso incorrecto: debes indicar el ID y la nueva descripcion. Ejemplo: task-cli update 1 "Comprar comida y cocinar"`)
		} else {
			id, parseErr := parseID(os.Args[2])
			if parseErr != nil {
				err = parseErr
			} else {
				description := strings.TrimSpace(strings.Join(os.Args[3:], " "))
				err = updateTask(id, description)
			}
		}

	case "delete":
		if len(os.Args) != 3 {
			err = errors.New("uso incorrecto: debes indicar únicamente el ID. Ejemplo: task-cli delete 1")
		} else {
			id, parseErr := parseID(os.Args[2])
			if parseErr != nil {
				err = parseErr
			} else {
				err = deleteTask(id)
			}
		}

	case "mark-in-progress":
		if len(os.Args) != 3 {
			err = errors.New("uso incorrecto: debes indicar únicamente el ID. Ejemplo: task-cli mark-in-progress 1")
		} else {
			id, parseErr := parseID(os.Args[2])
			if parseErr != nil {
				err = parseErr
			} else {
				err = updateTaskStatus(id, StatusInProgress)
			}
		}

	case "mark-done":
		if len(os.Args) != 3 {
			err = errors.New("uso incorrecto: debes indicar únicamente el ID. Ejemplo: task-cli mark-done 1")
		} else {
			id, parseErr := parseID(os.Args[2])
			if parseErr != nil {
				err = parseErr
			} else {
				err = updateTaskStatus(id, StatusDone)
			}
		}

	case "mark-todo":
		if len(os.Args) != 3 {
			err = errors.New("uso incorrecto: debes indicar únicamente el ID. Ejemplo: task-cli mark-todo 1")
		} else {
			id, parseErr := parseID(os.Args[2])
			if parseErr != nil {
				err = parseErr
			} else {
				err = updateTaskStatus(id, StatusTodo)
			}
		}

	case "list":
		if len(os.Args) == 2 {
			err = listTasks("")
		} else if len(os.Args) == 3 {
			filter := strings.ToLower(strings.TrimSpace(os.Args[2]))
			if filter != StatusTodo && filter != StatusInProgress && filter != StatusDone {
				err = fmt.Errorf("filtro invalido '%s'. Los estados permitidos son: todo, in-progress, done", os.Args[2])
			} else {
				err = listTasks(filter)
			}
		} else {
			err = errors.New("uso incorrecto: demasiados argumentos. Ejemplo: task-cli list [todo|in-progress|done]")
		}

	case "help", "--help", "-h":
		printUsage()
		return

	default:
		fmt.Fprintf(os.Stderr, "Error: comando desconocido '%s'.\n\n", command)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// ensureFile verifica si tasks.json existe en el directorio actual y lo crea si no existe.
func ensureFile() error {
	info, err := os.Stat(fileName)
	if errors.Is(err, os.ErrNotExist) {
		return os.WriteFile(fileName, []byte("[]\n"), 0644)
	}
	if err != nil {
		return fmt.Errorf("no se pudo verificar el archivo %s: %w", fileName, err)
	}
	if info.IsDir() {
		return fmt.Errorf("'%s' es un directorio, no un archivo valido", fileName)
	}
	return nil
}

// loadTasks lee las tareas desde el archivo JSON usando el modulo nativo os.
func loadTasks() ([]Task, error) {
	if err := ensureFile(); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, fmt.Errorf("error al leer %s: %w", fileName, err)
	}

	// Si el archivo esta vacio o solo tiene espacios, inicializar lista vacia
	if len(strings.TrimSpace(string(data))) == 0 {
		return []Task{}, nil
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("el archivo %s tiene un formato JSON corrupto o invalido: %w", fileName, err)
	}

	return tasks, nil
}

// saveTasks guarda la lista de tareas en tasks.json con indentacion legible.
func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("error al serializar tareas a JSON: %w", err)
	}

	data = append(data, '\n')
	if err := os.WriteFile(fileName, data, 0644); err != nil {
		return fmt.Errorf("error al guardar en %s: %w", fileName, err)
	}

	return nil
}

// parseID valida que el argumento recibido sea un numero entero positivo.
func parseID(raw string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("ID invalido '%s': debe ser un numero entero mayor que 0", raw)
	}
	return id, nil
}

// addTask crea una nueva tarea con ID autoincremental y estado inicial "todo".
func addTask(description string) error {
	if description == "" {
		return errors.New("la descripcion de la tarea no puede estar vacia")
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	nextID := 1
	for _, t := range tasks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}

	now := time.Now()
	newTask := Task{
		ID:          nextID,
		Description: description,
		Status:      StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tasks = append(tasks, newTask)
	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Printf("Task added successfully (ID: %d)\n", nextID)
	return nil
}

// updateTask modifica la descripcion de una tarea existente y actualiza updatedAt.
func updateTask(id int, newDescription string) error {
	if newDescription == "" {
		return errors.New("la nueva descripcion no puede estar vacia")
	}

	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Description = newDescription
			tasks[i].UpdatedAt = time.Now()
			if err := saveTasks(tasks); err != nil {
				return err
			}
			fmt.Printf("Task updated successfully (ID: %d)\n", id)
			return nil
		}
	}

	return fmt.Errorf("no se encontro ninguna tarea con el ID %d", id)
}

// deleteTask elimina una tarea segun su ID.
func deleteTask(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	index := -1
	for i, t := range tasks {
		if t.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		return fmt.Errorf("no se encontro ninguna tarea con el ID %d", id)
	}

	tasks = append(tasks[:index], tasks[index+1:]...)
	if err := saveTasks(tasks); err != nil {
		return err
	}

	fmt.Printf("Task deleted successfully (ID: %d)\n", id)
	return nil
}

// updateTaskStatus cambia el estado de una tarea (todo, in-progress, done).
func updateTaskStatus(id int, status string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now()
			if err := saveTasks(tasks); err != nil {
				return err
			}
			fmt.Printf("Task marked as %s (ID: %d)\n", status, id)
			return nil
		}
	}

	return fmt.Errorf("no se encontro ninguna tarea con el ID %d", id)
}

// listTasks imprime todas las tareas o las filtra segun su estado.
func listTasks(filterStatus string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	var filtered []Task
	for _, t := range tasks {
		if filterStatus == "" || t.Status == filterStatus {
			filtered = append(filtered, t)
		}
	}

	if len(filtered) == 0 {
		if filterStatus == "" {
			fmt.Println("No hay tareas registradas.")
		} else {
			fmt.Printf("No hay tareas con el estado '%s'.\n", filterStatus)
		}
		return nil
	}

	fmt.Printf("%-4s | %-12s | %-19s | %-19s | %s\n", "ID", "ESTADO", "CREADA", "ACTUALIZADA", "DESCRIPCION")
	fmt.Println(strings.Repeat("-", 85))
	for _, t := range filtered {
		fmt.Printf(
			"%-4d | %-12s | %-19s | %-19s | %s\n",
			t.ID,
			t.Status,
			t.CreatedAt.Format("2006-01-02 15:04:05"),
			t.UpdatedAt.Format("2006-01-02 15:04:05"),
			t.Description,
		)
	}

	return nil
}

// printUsage muestra la guia de comandos disponibles en la terminal.
func printUsage() {
	fmt.Println(`Task Tracker CLI (Golang)

Uso:
  task-cli <comando> [argumentos]

Comandos disponibles:
  add "<descripcion>"              Agrega una nueva tarea
  update <id> "<descripcion>"      Actualiza la descripcion de una tarea
  delete <id>                      Elimina una tarea por su ID
  mark-in-progress <id>            Marca una tarea como en progreso (in-progress)
  mark-done <id>                   Marca una tarea como realizada (done)
  list                             Lista todas las tareas
  list done                        Lista todas las tareas realizadas
  list todo                        Lista todas las tareas pendientes (no realizadas)
  list in-progress                 Lista todas las tareas en curso
  help                             Muestra esta guia de ayuda`)
}
