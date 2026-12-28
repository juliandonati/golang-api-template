# Instrucciones para agentes de IA

## Fuentes de verdad

- Contrato HTTP: `docs/swagger.json`. Usa este archivo como referencia principal para endpoints, parámetros, respuestas y esquemas HTTP.
- Diagramas Mermaid: `docs/diagrams/*.md`.
- Código de implementación: `internal/`.
- Dependencias y módulos: `go.mod`.
- Variables y perfiles de ejecución: `internal/configx`. Usa este paquete para guiarte cuando necesites saber que variables de entorno son necesarias según cada perfil de ejecución. No leas ni modifiques archivos `.env` (incluyendo `.env.dev` y `.env.prod`)

`README.md` no es una fuente de verdad técnica y debe permanecer sin cambios salvo solicitud explícita del usuario. No actualices README como efecto secundario de cambios de código, contrato, configuración o arquitectura.

## Stack exacto

- Lenguaje: Go.
- Module: `github.com/golang-api-template`.
- Framework HTTP: Gin.
- Base de datos: PostgreSQL.
- ORM y migraciones: GORM con el driver PostgreSQL.
- Autenticación y autorización: JWT; los roles y middlewares viven bajo `internal/securityx/jwtx`.
- Contraseñas: bcrypt.
- CORS: `github.com/rs/cors/wrapper/gin` con orígenes configurables.
- Variables de entorno: godotenv.
- Validación: go-playground/validator y validaciones registradas en `internal/validation`.
- Documentación: Swagger UI y Swaggo.
- Testing: testify.
- Integración con PostgreSQL: Testcontainers para el módulo de PostgreSQL; requiere Docker.

No agregues SQLite, frameworks alternativos ni ORM adicionales sin una solicitud explícita.



## Arquitectura

- Punto de entrada: `internal/cmd/main.go`.
- Configuración y carga de perfiles: `internal/configx`.
- Composición e inicio del servidor: `internal/server`.
- Dominios: `internal/user`, `internal/role` y `internal/health`.
- Seguridad y autenticación: `internal/securityx`, incluido JWT, CORS y hashing.
- Manejo centralizado de errores: `internal/errorx`.
- Utilidades compartidas de validación y pruebas: `internal/validation` e `internal/testx`.
- Documentación generada: `docs/`.

Mantén la separación existente:

1. Routes registran los endpoints.
2. Handlers leen la petición, llaman al servicio y escriben la respuesta.
3. Services contienen la lógica del dominio.
4. Repositories realizan el acceso a datos con GORM.
5. DTOs y mappers separan transporte y modelos internos.

Usa inyección de dependencias explícita y conserva interfaces en los servicios/repositorios cuando ya existan.

## Configuración

La ejecución carga `.env` y después el archivo del perfil activo definido por `ACTIVE_PROFILE`.

- Perfiles admitidos: `dev` y `prod`.
- Variables comunes: `JWT_KEY`, `JWT_DURATION`, `CORS_ALLOWED_ORIGINS`, `ADMIN_PASSWORD`.
- Desarrollo: `DB_USERNAME`, `DB_PASSWORD`, `DB_NAME`.
- Producción: `DSN`.
- En desarrollo, GORM puede ejecutar `AutoMigrate` para el modelo `User`.
- Nunca agregues credenciales reales ni confirmes archivos `.env` con secretos al repositorio.
- Los tests de integración no cargan `.env`: deben usar `LoadTestConfig`, que tiene configuración hardcodeada para el entorno de prueba.

## Comandos

- Ejecutar la API: `go run ./internal/cmd/.`
- Ejecutar todas las pruebas: `go test ./...`
- Ejecutar un paquete: `go test ./internal/user`
- Ejecutar una prueba específica: `go test ./internal/user -run 'NombreDeLaPrueba'`
- Formatear archivos Go: `gofmt -w <archivos>`
- Descargar o actualizar dependencias: `go mod tidy`
- Actualizar archivo de documentación con comentarios nuevos o modificados: `swag init -g internal/cmd/main.go -o ./docs`

## Convenciones de cambios

- Respeta las APIs existentes y la estructura handler/service/repository.
- Mantén los nombres de paquetes y archivos en Go actuales.
- Agrega validaciones mediante las convenciones existentes y registra tags personalizados cuando corresponda.
- Conserva el formato JSON y los errores definidos por `internal/errorx`; no agregues respuestas ad hoc.
- Protege endpoints sensibles con los middlewares JWT existentes y aplica autorización por rol o propietario donde corresponda.
- No cambies el prefijo `/api/v1` ni la estructura principal de rutas sin actualizar documentación y pruebas.
- Actualiza las anotaciones Swagger en Go y regenera `docs/` con `swag init -g internal/cmd/main.go -o ./docs` cuando cambien los contratos HTTP. No edites manualmente `docs/swagger.json`, `docs/swagger.yaml` ni `docs/docs.go`.
- Agrega pruebas unitarias para lógica nueva y pruebas de integración para comportamiento persistente o autenticación.
- Ejecuta primero la prueba más pequeña relacionada y luego `go test ./...` cuando el cambio lo permita.
- Revisa `go.mod` antes de introducir una dependencia; evita dependencias nuevas si una librería directa ya cubre el requisito.