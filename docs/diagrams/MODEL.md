## [GoLang API Template](../../README.md) >> [Diagramas](./DIAGRAMS.md) >>  MODEL

# Diagramas de MODEL


## User
```mermaid
classDiagram
    class User{
        + id : long
        + username : string
        + email : string
        + passwordHash : string
        + state : string
        + role : string
        + createdAt : Date
        + updatedAt : Date
    }
```
