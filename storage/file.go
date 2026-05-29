package storage

import (
	"encoding/json"
	"io"
	"os"

	"itto-cli/models"
)

const nomeDoArquivo = "tarefas.json"

func LerTarefas() ([]models.Tarefa, error) {
	file, err := os.Open(nomeDoArquivo)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Tarefa{}, nil
		}
		return nil, err
	}
	defer file.Close()

	var tarefas []models.Tarefa
	bytes, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	if len(bytes) == 0 {
		return tarefas, nil
	}

	err = json.Unmarshal(bytes, &tarefas)
	return tarefas, err
}

func SalvarTarefas(tarefas []models.Tarefa) error {
	bytes, err := json.MarshalIndent(tarefas, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(nomeDoArquivo, bytes, 0644)
}
