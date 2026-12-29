## [GoLang API Template](../../README.md) >> [Diagramas](./DIAGRAMS.md) >>  USER STATE

# Diagramas de USER STATE


## User
```mermaid
stateDiagram
[*] --> ACTIVE: createUser
ACTIVE --> INACTIVE: deactivateUser
INACTIVE --> ACTIVE: activateUser
INACTIVE --> BANNED: banUser
ACTIVE --> BANNED: banUser
BANNED --> [*]
```