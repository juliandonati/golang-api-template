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
Para los tests:
* github.com/stretchr/testify | Asserts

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

## ¿Cómo usar?

Primero, debes establecer las siguientes variables de entorno:
* JWT_KEY
* JWT_DURATION (en segundos)
* ACTIVE_PROFILE (dev, test, o prod)
* DB_ADDRESS
* DB_PASSWORD
