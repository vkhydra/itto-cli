package services

import (
	"errors"
	"time"

	"itto-cli/models"
	"itto-cli/storage"
)

func AdicionarTarefa(descricao string) (models.Tarefa, error) {
	tarefas, err := storage.LerTarefas()
	if err != nil {
		return models.Tarefa{}, err
	}

	novoID := 1
	if len(tarefas) > 0 {
		ultimaTarefa := tarefas[len(tarefas)-1]
		novoID = ultimaTarefa.ID + 1
	}

	novaTarefa := models.Tarefa{
		ID:        novoID,
		Descricao: descricao,
		Concluida: false,
		CriadaEm:  time.Now(),
	}

	tarefas = append(tarefas, novaTarefa)

	err = storage.SalvarTarefas(tarefas)
	if err != nil {
		return models.Tarefa{}, err
	}

	return novaTarefa, nil
}

func ListarTarefas() ([]models.Tarefa, error) {
	return storage.LerTarefas()
}

func ConcluirTarefa(id int) error {
	tarefas, err := storage.LerTarefas()
	if err != nil {
		return err
	}

	for i, tarefa := range tarefas {
		if tarefa.ID == id {
			tarefas[i].Concluida = true
			tarefas[i].ConcluidaEm = time.Now()
			return storage.SalvarTarefas(tarefas)
		}
	}

	return errors.New("Tarefa não encontrada")
}

func DeletarTarefa(id int) error {
	tarefas, err := storage.LerTarefas()
	if err != nil {
		return err
	}

	for i, tarefa := range tarefas {
		if tarefa.ID == id {
			tarefas = append(tarefas[:i], tarefas[i+1:]...)
			return storage.SalvarTarefas(tarefas)
		}
	}

	return errors.New("Tarefa não encontrada")
}
