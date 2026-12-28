# Golang API Template
Plantilla base para desarrollar **APIs RESTful** en **Go**, pensada para iniciar proyectos con una estructura organizada y funcionalidades listas para reutilizar.

Incluye la gestión de usuarios y autenticación, autorización con roles, configuración por perfiles de entorno, CORS, validación de datos y manejo centralizado de errores. La API cuenta además con endpoints de health check, documentación Swagger y pruebas unitarias y de integración.

## ¿Por qué usar esta template?
* **Arranque más rápido:** evita configurar desde cero una base estructurada para usuarios, autenticación, rutas y persistencia.
* **Con base clara y mantenible:** separa handlers, servicios, repositorios, DTOs y validaciones para facilitar la evolución del proyecto.
* **Seguridad integrada:** incluye autenticación con JWT, autorización por roles, hashes de contraseñas con bcrypt y configuración de CORS.
* **Preparada para desarrollo y producción:** permite trabajar con perfiles de entorno y una conexión a PostgreSQL configurable.
* **Documentación y pruebas incluidas:** Swagger facilita explorar la API y las pruebas unitarias y de integración ayudan a validar cambios desde el inicio.

## STACK
* **Lenguaje:** Go
* **Framework web:** Gin
* **Base de datos:** PostgreSQL
* **ORM:** GORM
* **Autenticación:** JWT
* **Seguridad:** bcrypt y CORS
* **Configuración:** perfiles de entorno con godotenv
* **Validación:** go-playground/validator
* **Documentación:** Swagger UI con Swaggo
* **Testing:** testify y Testcontainers con PostgreSQL

## GET STARTED: ¿Cómo utilizo este repositorio?

### 1.  Descargar PostgreSQL

[Haz click aquí para descargarlo](https://get.enterprisedb.com/postgresql/postgresql-19.0-4-windows-x64.exe)

Utilizaremos PostgreSQL para nuestro entorno de desarrollo.

Una vez instalado, podés crear el usuario y la base de datos de desarrollo utilizando SQL Shell (psql) con los siguientes comandos:

```sql
CREATE USER nombre_usuario WITH PASSWORD 'contraseña';
CREATE DATABASE nombre_bd OWNER nombre_usuario;
```

### 2. Instalar Docker Desktop

Los tests utilizan Testcontainers para iniciar una base de datos PostgreSQL dentro de un contenedor. Instalá [Docker Desktop para Windows](https://docs.docker.com/desktop/setup/install/windows-install/) y abrilo antes de ejecutar las pruebas. Esperá a que Docker Desktop indique que el motor está en funcionamiento.

### 3. Definir variables de entorno

*Los archivos .env declaran variables de entorno que generalmente son datos sensibles, o que modifican el comportamiento del programa sin meter mano en el código*

La raíz del proyecto incluye las plantillas `.env.example`, `.env.dev.example` y `.env.prod.example`. Copialas con los nombres reales desde la terminal:

```bash
cp .env.example .env
cp .env.dev.example .env.dev
# Solo si vas a usar el perfil prod localmente:
cp .env.prod.example .env.prod
```

(En powershell, el comando cp es Copy-Item)

El archivo `.env` define el perfil activo mediante `ACTIVE_PROFILE`, que puede ser `dev` o `prod`. Los archivos `.env.dev` y `.env.prod` contienen las variables de la configuración correspondiente.

Los perfiles utilizan estas variables comunes:
* JWT_KEY | Clave criptográfica con la que el servidor firma los JWT y verifica su autenticidad. Usá una clave segura de al menos 256 bits.
* JWT_DURATION | Cantidad de segundos hasta que expire un JWT.
* CORS_ALLOWED_ORIGINS | Orígenes permitidos para solicitudes CORS, separados por comas.
* ADMIN_PASSWORD | Contraseña del admin predeterminado de la API (username = 'admin'). Usá una contraseña segura y única.

En `.env.dev`, completá la conexión de PostgreSQL para desarrollo:
* DB_USERNAME | Nombre del usuario de la base de datos.
* DB_PASSWORD | Contraseña del usuario de la base de datos.
* DB_NAME | Nombre de la base de datos.

En `.env.prod` (necesaria solamente cuando se despliega la API en producción), completá `DSN` con la cadena de conexión completa de PostgreSQL.

Si vas a usar Git, tené en cuenta que los archivos `.env`, `.env.dev` y `.env.prod` están incluidos en `.gitignore`. Modificá los valores de ejemplo antes de ejecutar la API y no confirmes secretos reales.

### 4. Iniciar la API

Abre la terminal en la raíz del proyecto y ejecuta el siguiente comando, asi puedes iniciar la API en el perfil actual con las variables de entorno definidas anteriormente:

```bash
go run ./internal/cmd/.
```

¡Listo! Ya podés meterle mano a la plantilla y desarrollar tu propia API.

(Tras realizar cambios en la misma tendrás que iniciarla de vuelta para ver los cambios)

### ¿Querés ejecutar las pruebas?

Antes de correr las pruebas, asegurate de que Docker Desktop esté abierto y que el motor de Docker esté en funcionamiento. Luego ejecutá el siguiente comando en la terminal desde la raiz del proyecto:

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

## ARQUITECTURA 


[VER DIAGRAMAS](./docs/diagrams/DIAGRAMS.md)


### ESTRUCTURA DE DIRECTORIOS

```text
.
├── .env.example
├── .env.dev.example
├── .env.prod.example
├── AGENTS.md
├── docs/                       # Documentación Swagger y diagramas de arquitectura
│   ├── diagrams/
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── cmd/                    # Punto de entrada de la aplicación
│   │   └── main.go
│   ├── configx/                # Configuración y variables de entorno
│   ├── errorx/                 # Manejo de errores + su middleware
│   ├── health/                 # Endpoint de estado de la API
│   ├── role/                   # Modelo de roles
│   ├── securityx/              # Autenticación, CORS, hashing y JWT + su middleware
│   │   ├── auth/
│   │   ├── corsx/
│   │   ├── hasher/
│   │   └── jwtx/
│   ├── server/                 # Configuración e inicio del servidor
│   ├── testx/                  # Utilidades para pruebas
│   ├── user/                   # Dominio de usuarios
│   └── validation/             # Validación de DTOs
├── go.mod                      # Módulo y dependencias de Go
└── go.sum                      # Checksums de dependencias 
```

---
### [LISTA DE COSAS POR HACER](./TODO.md)

