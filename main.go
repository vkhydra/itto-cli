package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"itto-cli/services"

	"github.com/jedib0t/go-pretty/v6/table"
)

func mostrarAjuda() {
	fmt.Println("Uso do itto:")
	fmt.Println("  itto add \"Sua tarefa\"   - Adiciona uma nova tarefa")
	fmt.Println("  itto list               - Lista todas as tarefas")
	fmt.Println("  itto done <id>          - Marca uma tarefa como concluída")
	fmt.Println("  itto del <id>           - Apaga uma tarefa")
}

func main() {
	if len(os.Args) < 2 {
		mostrarAjuda()
		return
	}

	comando := os.Args[1]

	switch comando {
	case "add":
		if len(os.Args) != 3 {
			fmt.Println("Erro: uso incorreto. Exemplo: ./itto add \"Comprar café\"")
			return
		}

		descricao := strings.TrimSpace(os.Args[2])
		if descricao == "" {
			fmt.Println("Erro: a descrição da tarefa não pode estar vazia.")
			return
		}

		tarefa, err := services.AdicionarTarefa(descricao)
		if err != nil {
			fmt.Println("Erro ao salvar a tarefa:", err)
			return
		}

		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.AppendHeader(table.Row{"ID", "Descrição", "Status", "Criada Em"})
		t.AppendRow(table.Row{tarefa.ID, tarefa.Descricao, "Pendente", tarefa.CriadaEm.Format("02/01/2006 15:04")})
		t.SetStyle(table.StyleRounded)
		t.Render()

	case "list":
		if len(os.Args) != 2 {
			fmt.Println("Erro: o comando list não aceita argumentos extras.")
			return
		}

		tarefas, err := services.ListarTarefas()
		if err != nil {
			fmt.Println("Erro ao ler as tarefas:", err)
			return
		}

		if len(tarefas) == 0 {
			fmt.Println("Nenhuma tarefa encontrada. Aproveite o dia!")
			return
		}

		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.AppendHeader(table.Row{"ID", "Descrição", "Status", "Criada Em"})

		for _, tarefa := range tarefas {
			status := "Pendente"
			if tarefa.Concluida {
				status = "Concluída"
			}
			t.AppendRow(table.Row{tarefa.ID, tarefa.Descricao, status, tarefa.CriadaEm.Format("02/01/2006 15:04")})
		}
		t.SetStyle(table.StyleRounded)
		t.Render()

	case "done":
		if len(os.Args) != 3 {
			fmt.Println("Erro: uso incorreto. Exemplo: ./itto done 1")
			return
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Erro: o ID deve ser um número válido.")
			return
		}

		err = services.ConcluirTarefa(id)
		if err != nil {
			fmt.Println("Erro ao concluir tarefa:", err)
			return
		}
		fmt.Printf("Sucesso! Tarefa %d marcada como concluída.\n", id)

	case "del":
		if len(os.Args) != 3 {
			fmt.Println("Erro: uso incorreto. Exemplo: ./itto del 1")
			return
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Erro: o ID deve ser um número válido.")
			return
		}

		err = services.DeletarTarefa(id)
		if err != nil {
			fmt.Println("Erro ao deletar tarefa:", err)
			return
		}
		fmt.Printf("Sucesso! Tarefa %d foi apagada.\n", id)

	default:
		fmt.Println("Comando não reconhecido:", comando)
		mostrarAjuda()
	}
}
