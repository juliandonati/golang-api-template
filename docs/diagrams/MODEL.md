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
        + role : Role
        + createdAt : Date
        + updatedAt : Date
    }
```

## Role
```mermaid
classDiagram
    class Role{
        + id long
        + name string
        + desc string
        + createdAt : Date
        + updatedAt : Date
}
```