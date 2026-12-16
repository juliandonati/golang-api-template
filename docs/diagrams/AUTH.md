## [GoLang API Template](./README.md) >> [Diagramas](./DIAGRAMS.md) >>  Procesos de Autentificación

# Diagramas de Procesos de Autentificación

## Register
```mermaid
sequenceDiagram
autonumber
actor u as User
participant gui as RegisterGUI
participant e as ErrorHandler
participant h as AuthHandler
participant s as AuthService
participant r as UserRepository

u ->> gui:Completar formulario de registro

activate gui
gui->>e: POST /auth (RegisterDto)

activate e
e->>h:next()

activate h
Note over h: Mapea RegisterDto a User
h ->>s: registerUser(User)

activate s
s->>+r: existsByEmail(email)
r-->>-s: bool
break cuando el email ya está en uso
s-->>h: AppError
h-->>e: AppError
e-->>gui: 409 CONFLICT
gui-->>u: Diálogo de error por email en uso
end
s ->> +r: existsByUsername(username)
r-->>-s: bool
break cuando el nombre de usuario ya está  en uso
s-->>h: AppError
h-->>e: AppError
e-->>gui: 409 CONFLICT
gui-->>u: Diálogo de error por nombre de usuario en uso
end
s->>+r: saveUser(User)
r-->>-s: User
s-->>h: User
deactivate s

Note over h: Mapea User a CreatedUserDto
h-->>e: CreatedUserDto
deactivate h

e-->>gui: (201 CREATED, CreatedUserDto)
deactivate e

gui-->>u: Diálogo de éxito del registro
deactivate gui

```

## Login