## [GoLang API Template](../../README.md) >> [Diagramas](./DIAGRAMS.md) >>  DTO

# Diagramas de DTO
Categorizados por el dominio al que pertenecen los datos

## User
```mermaid
classDiagram
class RegisterDto{
    + username : string
    + email : string
    + password : string
}
class CreatedUserDto{
    + id : long
    + username : long
    + email : string
    + role : Role
    + createdAt : Date
}
class LoginDto{
    + username : string
    + password : string
}
class UserPublicInfoDto{
    + id : string
    + username : string
}
```