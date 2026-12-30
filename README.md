# Plantilla de una API RESTful en GoLang
[![CI](https://github.com/juliandonati/golang-api-template/actions/workflows/main.yml/badge.svg)](https://github.com/juliandonati/golang-api-template/actions/workflows/main.yml)
![Go Version](https://img.shields.io/github/go-mod/go-version/juliandonati/golang-api-template)
![Gin](https://img.shields.io/badge/Gin-00ADD8?logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?logo=docker&logoColor=white)
![Swagger](https://img.shields.io/badge/Swagger-85EA2D?logo=swagger&logoColor=black)

Plantilla base para desarrollar **APIs RESTful** en **Go**, pensada para iniciar proyectos con una estructura organizada y funcionalidades listas para reutilizar.

Incluye la gestión de usuarios y autenticación, autorización con roles, configuración por perfiles de entorno, CORS, validación de datos y manejo centralizado de errores. La API cuenta además con endpoints de health check, documentación Swagger y pruebas unitarias y de integración.

## ¿Por qué usar esta template?
* **Arranque más rápido:** evita configurar desde cero una base estructurada para usuarios, autenticación, rutas y persistencia.
* **Con base clara y mantenible:** separa handlers, servicios, repositorios, DTOs y validaciones para facilitar la evolución del proyecto.
* **Seguridad integrada:** incluye autenticación con JWT, autorización por roles, hashes de contraseñas con bcrypt y configuración de CORS.
* **Preparada para desarrollo y producción:** permite trabajar con perfiles de entorno y una conexión a PostgreSQL configurable.
* **Documentación y pruebas incluidas:** Swagger facilita explorar la API y las pruebas unitarias y de integración ayudan a validar cambios desde el inicio.

## Stack tecnológico
* **Lenguaje:** Go
* **Framework web:** Gin
* **Base de datos:** PostgreSQL
* **ORM:** GORM
* **Autenticación:** JWT firmado con HMAC-SHA-256 (HS256)
* **Seguridad:** bcrypt y CORS
* **Configuración:** perfiles de entorno con godotenv
* **Validación:** go-playground/validator
* **Documentación:** Swagger UI con Swaggo
* **Testing:** testify y Testcontainers con PostgreSQL
* **CI:** GitHub Actions
* **Contenedorización:** Docker y Docker Compose para el entorno de desarrollo y la ejecución de la API
* **Migraciones:** Goose para administrar cambios del esquema de la base de datos

## Endpoints principales

Base URL: `/api/v1`

### Health check

| Método | Ruta | Descripción | Acceso |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Verifica que el servidor esté activo y responde con `Pong` y el tiempo de respuesta | Público |

### Autenticación

| Método | Ruta | Descripción | Acceso |
| :--- | :--- | :--- | :--- |
| `POST` | `/auth/register` | Registra un usuario con rol `ROLE_USER` | Público |
| `POST` | `/auth/login` | Inicia sesión y devuelve un JWT (`Bearer`) | Público |

### Perfil propio

| Método | Ruta | Descripción | Acceso |
| :--- | :--- | :--- | :--- |
| `GET` | `/users/me` | Obtiene la información pública del usuario autenticado | Autenticado |
| `GET` | `/users/me/details` | Obtiene la información privada del usuario autenticado | Autenticado |
| `PATCH` | `/users/me/username` | Actualiza el nombre de usuario propio | Autenticado |
| `PATCH` | `/users/me/email` | Actualiza el correo electrónico propio | Autenticado |
| `PATCH` | `/users/me/password` | Actualiza la contraseña propia | Autenticado |

### Gestión de usuarios

| Método | Ruta | Descripción | Acceso |
| :--- | :--- | :--- | :--- |
| `GET` | `/users/{id}` | Obtiene la información pública de un usuario | Público |
| `GET` | `/users/{id}/details` | Obtiene la información privada de un usuario | Admin |
| `POST` | `/users` | Crea un usuario con cualquier rol | Admin |
| `PATCH` | `/users/{id}/username` | Actualiza el nombre de usuario de un usuario | Propietario / Admin |
| `PATCH` | `/users/{id}/email` | Actualiza el correo electrónico de un usuario | Propietario / Admin |
| `PATCH` | `/users/{id}/password` | Actualiza la contraseña de un usuario | Propietario / Admin |
| `PATCH` | `/users/{id}/role` | Cambia el rol de un usuario (`ROLE_USER` / `ROLE_ADMIN`) | Admin |
| `POST` | `/users/{id}/deactivate` | Desactiva la cuenta de un usuario | Admin |
| `POST` | `/users/{id}/reactivate` | Reactiva una cuenta desactivada | Admin |
| `POST` | `/users/{id}/ban` | Banea permanentemente a un usuario | Admin |
| `DELETE` | `/users/{id}` | Elimina un usuario por ID | Admin |

## Primeros pasos

### 1. Instalar Docker

Docker se usa tanto para levantar PostgreSQL durante el desarrollo como para ejecutar las pruebas con Testcontainers. En Windows, instalá [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/) y asegurate de que el motor esté en funcionamiento. En Linux o macOS alcanza con tener Docker y Docker Compose activos. No hace falta instalar PostgreSQL localmente.

<details>
<summary>Alternativa opcional: usar PostgreSQL instalado localmente</summary>

Podés crear un usuario y una base de datos desde `psql`; configurá `.env.dev` con esos mismos datos y `DB_HOST=localhost`:

```sql
CREATE USER nombre_usuario WITH PASSWORD 'contraseña';
CREATE DATABASE nombre_bd OWNER nombre_usuario;
```

</details>

### 2. Definir variables de entorno

*Los archivos .env declaran variables de entorno que generalmente son datos sensibles o modifican el comportamiento del programa sin cambiar el código.*

La raíz del proyecto incluye las plantillas `.env.example`, `.env.dev.example` y `.env.prod.example`. Copialas con los nombres reales desde la terminal:

```bash
cp .env.example .env
cp .env.dev.example .env.dev
# Solo si vas a usar el perfil prod localmente:
cp .env.prod.example .env.prod
```

(En PowerShell, el comando `cp` es `Copy-Item`.)

El archivo `.env` define `ACTIVE_PROFILE`, que puede ser `dev` o `prod`. `.env.dev` y `.env.prod` contienen la configuración del perfil correspondiente.

Las plantillas definen estas variables:
* En `.env`: `ACTIVE_PROFILE` (`dev` o `prod`).
* En ambos perfiles: `JWT_KEY`, `JWT_DURATION`, `CORS_ALLOWED_ORIGINS` y `ADMIN_PASSWORD`.
* En `.env.dev`: `DB_USERNAME`, `DB_PASSWORD` y `DB_NAME`.
* En `.env.prod`: `DSN`, con la cadena de conexión completa de PostgreSQL.

`CORS_ALLOWED_ORIGINS` acepta varios orígenes separados por comas y sin espacios, por ejemplo: `http://localhost:3000,https://mi-dominio.com`.

En desarrollo, la configuración también requiere `DB_HOST`. Compose lo establece automáticamente en `db` para la API dentro del contenedor. Si vas a ejecutar la API desde tu terminal o IDE, agregá `DB_HOST=localhost` a `.env.dev`. El servicio PostgreSQL de Compose usa `postgres` como usuario, `postgres` como contraseña y `golang_api_template` como base de datos; para la opción B del siguiente paso, configurá también `DB_USERNAME`, `DB_PASSWORD` y `DB_NAME` con esos valores en `.env.dev`.

Si desplegás desde el `Dockerfile` en una plataforma como Render, no hace falta crear `.env.prod`: cargá las variables de producción en el panel de la plataforma, incluyendo `ACTIVE_PROFILE=prod`.

Los archivos `.env`, `.env.dev`, `.env.prod` y `.env.test` están incluidos en `.gitignore`. Modificá los valores de ejemplo antes de ejecutar la API y no confirmes secretos reales.

### 3. Iniciar la API en desarrollo

El `docker-compose.yaml` permite elegir entre estas dos opciones desde la raíz del proyecto:

**Opción A: levantar la API y PostgreSQL en Docker**

```bash
docker compose --profile dev up --build -d
```

La API queda disponible en `http://localhost:8080`. Compose configura la conexión entre los contenedores.

**Opción B: levantar solo PostgreSQL en Docker y ejecutar la API localmente**

```bash
docker compose --profile dev up -d db
go run ./internal/cmd/.
```

Antes de ejecutar la API, configurá `.env.dev` como se indicó arriba, incluyendo `DB_HOST=localhost` y las credenciales del servicio PostgreSQL de Compose.

¡Listo! Ya podés meterle mano a la plantilla y desarrollar tu propia API.

### ¿Querés ejecutar las pruebas?

Asegurate de que el motor de Docker esté en funcionamiento. No hace falta levantar `docker compose` antes: Testcontainers crea y administra su propio contenedor temporal de PostgreSQL. Desde la raíz del proyecto, ejecutá:

```bash
go test ./...
```

### ¿Modificaste la documentación y querés aplicar los cambios?

Ejecutá el siguiente comando desde la raíz del proyecto en la terminal:

```bash
swag init -g internal/cmd/main.go -o ./docs
```

Este comando genera el archivo [`docs/swagger.json`](./docs/swagger.json), una especificación estructurada de la API. Es muy útil al trabajar con herramientas de IA: define el contrato de los endpoints y permite que la IA tenga un contexto preciso para proponer cambios o generar código compatible con la API.

Para ver la documentación, ahora solo tenés que ingresar a la siguiente ruta, si es que no cambiaste la ruta principal de la API:

[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

### ¿Necesitás migrar la base de datos?

Para modificar el esquema, agregá un nuevo archivo `.sql` en `internal/migrate/migrations/`. Usá un número de versión único y mayor que el de las migraciones existentes, seguido de una descripción; por ejemplo, `00002_add_user_status.sql`. No modifiques una migración que ya se haya aplicado: creá una nueva.

Incluí las secciones `Up` y `Down` que Goose usa para aplicar y revertir la migración:

```sql
-- +goose Up
-- Escribí aquí los cambios del esquema.

-- +goose Down
-- Escribí aquí cómo revertir esos cambios.
```

Al iniciar la API, Goose ejecuta automáticamente las migraciones pendientes sobre la base de datos configurada para el perfil activo, tanto con `go run ./internal/cmd/.` como dentro de Docker. No hace falta ejecutar un comando de migración por separado.

## Arquitectura


- [Diagramas de arquitectura y flujo](./docs/diagrams/DIAGRAMS.md)


### Estructura de directorios

```text
golang-api-template/
├── .github/
│   ├── copilot-instructions.md
│   └── workflows/
│       └── main.yml
├── docs/
│   ├── diagrams/
│   │   └── DIAGRAMS.md
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── cmd/
│   │   └── main.go
│   ├── configx/
│   │   └── configx.go
│   ├── errorx/
│   │   ├── errorx.go
│   │   └── middleware.go
│   ├── health/
│   │   ├── handler.go
│   │   ├── handler_test.go
│   │   └── routes.go
│   ├── migrate/
│   │   ├── migrations/
│   │   │   └── 00001_create_users.sql
│   │   └── migrate.go
│   ├── role/
│   │   └── model.go
│   ├── securityx/
│   │   ├── auth/
│   │   │   ├── handler.go
│   │   │   ├── integration_test.go
│   │   │   ├── mapper.go
│   │   │   ├── routes.go
│   │   │   ├── service.go
│   │   │   └── service_test.go
│   │   ├── corsx/
│   │   │   └── middleware.go
│   │   ├── hasher/
│   │   │   └── hasher.go
│   │   ├── jwtx/
│   │   │   ├── jwtx.go
│   │   │   └── middleware.go
│   │   └── dto.go
│   ├── server/
│   │   └── server.go
│   ├── state/
│   │   └── model.go
│   ├── testx/
│   │   └── testx.go
│   ├── user/
│   │   ├── dto.go
│   │   ├── handler.go
│   │   ├── integration_test.go
│   │   ├── mapper.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   ├── routes.go
│   │   ├── service.go
│   │   └── service_test.go
│   └── validation/
│       └── validation.go
├── .env.dev.example
├── .env.example
├── .env.prod.example
├── .gitignore
├── AGENTS.md
├── Dockerfile
├── README.md
├── docker-compose.yaml
├── .dockerignore
├── go.mod
└── go.sum
```


---

> **Alcance:** Esta plantilla está enfocada en ofrecer una base sólida y reutilizable para gestión de usuarios, autenticación JWT y control de acceso por roles (RBAC), sin incluir dominios de negocio ni relaciones complejas entre entidades.
