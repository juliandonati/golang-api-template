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

### 2. Definir variables de entorno 

*Los archivos .env declaran variables de entorno que generalmente son datos sensibles, o que modifican el comportamiento del programa sin meter mano en el código*

Primero, tenés que crear un archivo ".env" (o definir variables de entorno en la IDE o el sistema) que defina el perfil que estás utilizando actualmente.

Acá definirás el perfil activo de la siguiente manera (puede ser "dev" para el desarrollo local, o "prod" para la API en producción)

**.env**
```
ACTIVE_PROFILE=dev
```

Luego, tenés que crear dos archivos más: ".env.dev" y ".env.prod".

Estos contienen:
* JWT_KEY | Clave criptográfica con la que el servidor firma los JWT al crearlos, y verifica su autenticidad al recibirlos. Procura crear uno muy seguro. Existen generadores en línea (procura utilizar una clave de 256 bits). 
* JWT_DURATION | Los segundos que dura un JWT hasta expirarse. 
* DB_USERNAME | El nombre del usuario de tu base de datos
* DB_PASSWORD | La contraseña de tu base de datos
* DB_NAME | El nombre de tu base de datos

**.env.dev**
```
JWT_KEY=jwtkeydedevelopment
JWT_DURATION=600
DB_USERNAME=dev_user
DB_PASSWORD=1234
DB_NAME=api_template
```

**.env.prod** (valores de ejemplo, procura usar diferentes)
```
JWT_KEY=2ac1d4181d5cf966e1e93291825f06d26e428930070ea2db4e9b488b6edbf0dc
JWT_DURATION=600
DB_USERNAME=prod_user
DB_PASSWORD=contraseñamuysegura
DB_NAME=nombre_de_mi_bd_de_prod
```

Si vas a usar git, **¡acordate de que su ruta de archivo se encuentre en .gitignore!** Si estos archivos salen en tu repositorio, deberás cambiar todos estos valores.

### 3. Iniciar la API

Abre la terminal en la raiz del proyecto y ejecuta el siguiente comando, asi puedes iniciar la API en el perfil actual con las variables de entorno definidas anteriormente:

```
$ go run ./internal/cmd/.
```

¡Listo! Ya podés meterle mano a la plantilla y desarrollar tu propia API.

(Tras realizar cambios en la misma tendrás que iniciarla de vuelta para ver los cambios)

### ¿Querés ejecutar las pruebas?

Solo tenés que correr el siguiente comando en la terminal desde la raiz del proyecto:

```
$ go test .
```

### ¿Modificaste la documentación y querés aplicar los cambios?

Ejecutá el siguiente comando desde la raíz del proyecto en la terminal:

```
$ swag init -g internal/cmd/main.go -o ./docs
```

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

- internal/
  - cmd/ (acá van los 'puntos de entrada' del proyecto)
      - api/
          - main.go 
  - user/
      - handler.go (sería el controlador/gestor)
      - service.go (acá van las reglas de negocio)
      - repository.go (comunicación con la base de datos)
      - model.go (clase 'user')
      - dto.go (dtos de 'user', RegisterDto, LoginDto, etc.)
---
### [LISTA DE COSAS POR HACER](./TODO.md)

