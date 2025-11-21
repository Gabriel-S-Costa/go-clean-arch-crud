# Projeto de arquitetura em Go

O projeto consiste em realizar o cadastro e listagem de usuários do sistema.

# Objetivo 

Implementar uma arquitetura de projeto em Go com base na Clean Arch

# Endpoints:

    ## POST: /users

        Cadastro dos usuários.

        ### Payload:
        ```
            {
                "name": "user1",
                "email": "user1@email.com",
            }
        ```

    ## GET: /users
    
        Lista todos os usários cadastrados
