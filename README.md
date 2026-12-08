# Task Tracker CLI (Golang)

Aplicación de interfaz de línea de comandos (CLI) desarrollada en **Go (Golang)** para gestionar y hacer seguimiento de tareas desde la terminal, siguiendo la especificación oficial de [roadmap.sh - Task Tracker](https://roadmap.sh/projects/task-tracker).

## Características y Cumplimiento de Requisitos

- **Cero dependencias externas:** Construido únicamente con la librería estándar de Go (`os`, `encoding/json`, `fmt`, `strconv`, `strings`, `time`, `errors`).
- **Almacenamiento JSON local:** Guarda las tareas en `tasks.json` dentro del directorio actual. Si el archivo no existe, lo crea automáticamente.
- **Argumentos posicionales:** Recibe las acciones y parámetros directamente desde la línea de comandos (`os.Args`).
- **Manejo de errores y casos extremos:** Valida IDs no numéricos o inexistentes, descripciones vacías, filtros inválidos, falta de argumentos y archivos JSON vacíos o corruptos.

## Propiedades de cada tarea (`tasks.json`)

Cada registro almacenado cuenta con las siguientes propiedades:
- `id`: Identificador único numérico autoincremental.
- `description`: Descripción de la tarea.
- `status`: Estado actual (`todo`, `in-progress`, `done`).
- `createdAt`: Fecha y hora de creación.
- `updatedAt`: Fecha y hora de la última modificación.

## Compilación e Instalación

1. Abre una terminal en la carpeta del proyecto.
2. Compila el ejecutable:

**En Windows (PowerShell o CMD):**
```bash
go build -o task-cli.exe main.go
```

**En Linux / macOS:**
```bash
go build -o task-cli main.go
```

*(También puedes ejecutarlo directamente sin compilar usando `go run main.go <comando> [argumentos]`).*

## Ejemplos de Uso

*(En Windows PowerShell usa `.\task-cli.exe` en lugar de `./task-cli`)*

```bash
# Agregar nuevas tareas
./task-cli add "Comprar comida"
# Salida: Task added successfully (ID: 1)

# Actualizar una tarea existente
./task-cli update 1 "Comprar comida y preparar la cena"

# Marcar una tarea como en progreso o realizada
./task-cli mark-in-progress 1
./task-cli mark-done 1

# Listar todas las tareas
./task-cli list

# Listar tareas filtradas por estado
./task-cli list done
./task-cli list todo
./task-cli list in-progress

# Eliminar una tarea
./task-cli delete 1
```
