## [GoLang API Template](../../README.md) >> [Diagramas](./DIAGRAMS.md) >>  Procesos de Autentificación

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

```mermaid
sequenceDiagram
autonumber
actor u as User
participant gui as LoginGUI
participant e as ErrorHandler
participant h as AuthHandler
participant s as AuthService
participant r as UserRepository

u->>gui: Completar formulario de inicio de sesión
activate gui

gui->>e: POST /login (LoginDto)
activate e

e->>h: next()
activate h
Note over h: Mapea LoginDto a User

h->>s: LoginUser(User)
activate s

s->>+r: GetByUsername(username)
r-->>-s: User, error
break Cuando no se encuentra el usuario
s-->>h: AppError
h-->>e: AppError
e-->>gui: 401 UNAUTHORIZED
gui-->>u: "Combinación de nombre y contraseña incorrecta"
end

s->>s: securityx.Matches(passwordHash,password)
break Cuando la contraseña no es la correcta
s-->>h: AppError
h-->>e: AppError
e-->>gui: 401 UNAUTHORIZED
gui-->>u: "Combinación de nombre y contraseña incorrecta"
end

Note over s: Crea JWT a partir de User
s-->>h: JWT
deactivate s

h-->>e: JWT
deactivate h

e-->>gui: (200 OK, JWT)
deactivate e

gui-->>u: Éxito de inicio de sesión
deactivate gui
```