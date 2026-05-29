# itto-cli

Um gerenciador de tarefas simples, rápido e focado no terminal, desenvolvido em Go.

## Como instalar

Para compilar e instalar a ferramenta globalmente no seu computador, rode o comando abaixo na raiz do projeto:

`go build -o $(go env GOPATH)/bin/itto main.go`

## Como usar

Adicionar uma nova tarefa:
`itto add "Sua tarefa aqui"`

Listar todas as tarefas salvas:
`itto list`

Marcar uma tarefa como concluída:
`itto done <ID>`

Apagar uma tarefa permanentemente:
`itto del <ID>`