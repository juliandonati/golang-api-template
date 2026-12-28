# Golang API Template
Este repositorio contiene la plantilla de la que partiré para realizar **APIs RESTful** en **GoLang**.

Contiene lo básico y lo necesario, un ejemplo, y módulo de seguridad y autenticación.

Esta API RESTful abarca el dominio de un Usuario, que posee:
- Handler, Service y Repository
- Mapper
- DTOs
- Validación de Campos
- Middleware de Manejo de Errores



## STACK
* **Lenguaje de programación:** GOLANG
* **Framework Web:** GIN
* **ORM:** GORM
* **DRIVER de BD:** SQLITE (en memoria)
* **Documentación:** Swagger UI + Swaggo

---
Librerías externas para los tests:
* github.com/stretchr/testify | Asserts
* github.com/testcontainers/testcontainers-go/modules/postgres | BD de PostgreSQL dockerizada para testing

## GET STARTED: ¿Cómo utilizo este repositorio?

### 1.  Descargar PostgreSQL

[Haz click aquí para descargarlo](https://get.enterprisedb.com/postgresql/postgresql-19.0-4-windows-x64.exe)

Utilizaremos PostgreSQL para nuestro entorno de desarrollo.

Una vez instalado, podés crear el usuario y la base de datos de desarrollo utilizando SQL Shell (psql) con los siguientes comandos:

```
$ CREATE USER nombre_usuario WITH PASSWORD 'contraseña';
$ CREATE DATABASE nombre_bd OWNER nombre_usuario;
```

### 2. Instalar Docker Desktop

Los tests utilizan Testcontainers para iniciar una base de datos PostgreSQL dentro de un contenedor. Instalá [Docker Desktop para Windows](https://docs.docker.com/desktop/setup/install/windows-install/) y abrilo antes de ejecutar las pruebas. Esperá a que Docker Desktop indique que el motor está en funcionamiento.

### 3. Definir variables de entorno

*Los archivos .env declaran variables de entorno que generalmente son datos sensibles, o que modifican el comportamiento del programa sin meter mano en el código*

Primero, tenés que crear un archivo ".env" (o definir variables de entorno en la IDE o el sistema) que defina el perfil que estás utilizando actualmente.

Acá definirás el perfil activo de la siguiente manera (puede ser "dev" para el desarrollo local, o "prod" para la API en producción)

**.env**
```
ACTIVE_PROFILE=dev
```

Luego, tenés que crear dos archivos más: ".env.dev" y ".env.prod".

Ambos perfiles utilizan estas variables:
* JWT_KEY | Clave criptográfica con la que el servidor firma los JWT y verifica su autenticidad. Usá una clave segura de al menos 256 bits.
* JWT_DURATION | Cantidad de segundos hasta que expire un JWT.
* CORS_ALLOWED_ORIGINS | Orígenes permitidos para solicitudes CORS, separados por comas.
* ADMIN_PASSWORD | Contraseña del admin predeterminado de la API (username = 'admin'). Usá una contraseña segura y única.

Para desarrollo, la conexión a PostgreSQL se configura con:
* DB_USERNAME | Nombre del usuario de la base de datos.
* DB_PASSWORD | Contraseña del usuario de la base de datos.
* DB_NAME | Nombre de la base de datos.

En producción, configurá la conexión mediante `DSN`, la cadena de conexión completa de PostgreSQL.

**.env.dev**
```
JWT_KEY=jwtkeydedevelopment
JWT_DURATION=600
DB_USERNAME=dev_user
DB_PASSWORD=1234
DB_NAME=api_template
CORS_ALLOWED_ORIGINS=http://localhost:3000
ADMIN_PASSWORD=cambiar_por_una_contraseña_segura
```

**.env.prod** (valores de ejemplo, procura usar diferentes)
```
JWT_KEY=2ac1d4181d5cf966e1e93291825f06d26e428930070ea2db4e9b488b6edbf0dc
JWT_DURATION=600
DSN=postgres://usuario:password@host:5432/nombre_bd?sslmode=require
CORS_ALLOWED_ORIGINS=https://tu-dominio.com
ADMIN_PASSWORD=cambiar_por_una_contraseña_segura_en_prod
```

Si vas a usar git, **¡acordate de que su ruta de archivo se encuentre en .gitignore!** Si estos archivos salen en tu repositorio, deberás cambiar todos estos valores.

### 4. Iniciar la API

Abre la terminal en la raiz del proyecto y ejecuta el siguiente comando, asi puedes iniciar la API en el perfil actual con las variables de entorno definidas anteriormente:

```
$ go run ./internal/cmd/.
```

¡Listo! Ya podés meterle mano a la plantilla y desarrollar tu propia API.

(Tras realizar cambios en la misma tendrás que iniciarla de vuelta para ver los cambios)

### ¿Querés ejecutar las pruebas?

Antes de correr las pruebas, asegurate de que Docker Desktop esté abierto y que el motor de Docker esté en funcionamiento. Luego ejecutá el siguiente comando en la terminal desde la raiz del proyecto:

```
$ go test .
```

### ¿Modificaste la documentación y querés aplicar los cambios?

Ejecutá el siguiente comando desde la raíz del proyecto en la terminal:

```
$ swag init -g internal/cmd/main.go -o ./docs
```

Este comando genera el archivo [`docs/swagger.json`](./docs/swagger.json), una especificación estructurada de la API. Es muy útil al trabajar con herramientas de IA: define el contrato de los endpoints y permite que la IA tenga un contexto preciso para proponer cambios o generar código compatible con la API.

Para ver la documentación, ahora solo tenés que ingresar a la siguiente ruta, si es que no cambiaste la ruta principal de la API:

[localhost:8080/swagger/index.html](localhost:8080/swagger/index.html)

## ARQUITECTURA 

---
[VER DIAGRAMAS](./docs/diagrams/DIAGRAMS.md)
---

### Middleware

#### ErrorHandler
Recibe el error ocurrido, si lo hay, en el handler, y devuelve una respuesta en JSON limpia y ordenada.

### Handler
Se encarga de mappear el DTO recibido a una entidad, y devolver respuestas

### Service
Se encarga de la lógica de negocio 

### Repository
Se encarga de comunicarse con la Base de Datos mediante Queries SQL

### ESTRUCTURA DE DIRECTORIOS

```text
.
├── docs/                       # Documentación Swagger y diagramas de arquitectura
│   └── diagrams/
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
└── go.sum                      # Checksums de dependencias (hash SHA-256 que verifica que el código de las librerías
                                                            externas descargadas en el proyecto no haya sido alterado ni corrupto)
```

---
### [LISTA DE COSAS POR HACER](./TODO.md)

