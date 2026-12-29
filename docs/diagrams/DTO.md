## [GoLang API Template](../../README.md) >> [Diagramas](./DIAGRAMS.md) >>  DTO

# Diagramas de DTO
Categorizados por el handler con el que se intercambian los datos

## User
```mermaid
classDiagram
class CreateUserDTO{
    + ID : long
    + username : string
    + email : string
    + role : string
    + createdAt : Time
}

class CreatedUserDTO{
    + ID : long
    + username : long
    + email : string
    + role : Role
    + createdAt : Time
}

class UpdatePasswordDTO{
    + password : string
}

class UpdateEmailDTO{
    + email : string
}

class UpdateUsernameDTO{
    + username : string
}

class UpdateRoleDTO{
    + role : string
}

class UserPublicInfoDTO{
    + ID : string
    + username : string
}

class UserPrivateInfoDTO{
    + ID : long
    + username : string
    + email : string
    + state : string
    + role : string
    + createdAt : Time
    + updatedAt : Time
}
```

## Auth
```mermaid
classDiagram
class RegisterDTO{
    + username : string
    + email : string
    + password : string
}
class LoginDTO{
    + username : string
    + password : string
}
class TokenResponseDTO{
    + accessToken : string
    + tokenType : string
    + expiresIn : string
}
```