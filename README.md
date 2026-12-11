# Golang API Template
Este repositorio contiene la plantilla de la que parto para realizar APIs en GoLang.

Contiene lo básico y lo necesario, un ejemplo, y módulo de seguridad y autenticación.

El ejemplo será del dominio de un Usuario.


## STACK
* Lenguaje de programación: GOLANG
* Framework Web: GIN
* ORM: GORM
* DRIVER de BD: SQLITE (en memoria)

## ARQUITECTURA

Controlador - Servicio - Repositorio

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
