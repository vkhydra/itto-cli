package models

import "time"

type Tarefa struct {
	ID          int       `json:"id"`
	Descricao   string    `json:"descricao"`
	Concluida   bool      `json:"concluida"`
	CriadaEm    time.Time `json:"criada_em"`
	ConcluidaEm time.Time `json:"concluida_em"`
}
