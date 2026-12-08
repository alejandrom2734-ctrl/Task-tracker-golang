# Task Tracker (Go)

Aplicación de consola en Go para llevar el control de tareas desde la terminal. Es la implementación del proyecto [Task Tracker de roadmap.sh](https://roadmap.sh/projects/task-tracker).

Está hecha solo con la librería estándar de Go, sin dependencias externas. Las tareas se guardan localmente en un archivo `tasks.json` dentro de la carpeta donde corras el programa; si todavía no existe, se crea automáticamente.

## Cómo compilar y ejecutar

Necesitas tener Go instalado (versión 1.22 o superior). Abre la terminal en la carpeta del proyecto y compila el binario:

En Windows:
```powershell
go build -o task-cli.exe main.go
```

En Linux / macOS:
```bash
go build -o task-cli main.go
```

También se puede correr sin compilar usando `go run main.go <comando>`.

## Uso

*(En Windows PowerShell usa `.\task-cli.exe` en lugar de `./task-cli`)*

```bash
# Agregar una tarea
./task-cli add "Terminar la práctica de redes"

# Editar la descripción por ID
./task-cli update 1 "Terminar y subir la práctica de redes"

# Eliminar una tarea
./task-cli delete 1

# Cambiar el estado
./task-cli mark-in-progress 1
./task-cli mark-done 1

# Listar tareas (todas o filtradas)
./task-cli list
./task-cli list todo
./task-cli list in-progress
./task-cli list done
```

## Estructura de `tasks.json`

Cada tarea se guarda con este formato:

```json
{
  "id": 1,
  "description": "Terminar la práctica de redes",
  "status": "todo",
  "createdAt": "2026-12-08T14:00:00Z",
  "updatedAt": "2026-12-08T14:00:00Z"
}
```