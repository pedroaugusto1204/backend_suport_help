package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Categoria string
type Prioridade string
type Status string

const (
	CategoriaHardware    Categoria = "Hardware"
	CategoriaSoftware    Categoria = "Software"
	CategoriaRede        Categoria = "Rede"
	CategoriaAcessoLogin Categoria = "Acesso/Login"
	CategoriaOutros      Categoria = "Outros"

	PrioridadeBaixa   Prioridade = "Baixa"
	PrioridadeMedia   Prioridade = "Media"
	PrioridadeAlta    Prioridade = "Alta"
	PrioridadeUrgente Prioridade = "Urgente"

	StatusAberto            Status = "Aberto"
	StatusEmAndamento       Status = "Em andamento"
	StatusAguardandoUsuario Status = "Aguardando usuario"
	StatusResolvido         Status = "Resolvido"
	StatusFechado           Status = "Fechado"
)

type Chamado struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Titulo       string     `gorm:"type:varchar(200);not null" json:"titulo"`
	Descricao    string     `gorm:"type:text;not null" json:"descricao"`
	Categoria    Categoria  `gorm:"type:varchar(50);not null" json:"categoria"`
	Prioridade   Prioridade `gorm:"type:varchar(20);not null" json:"prioridade"`
	Status       Status     `gorm:"type:varchar(50);default:'Aberto'" json:"status"`
	UsuarioID    uuid.UUID  `gorm:"type:uuid;not null" json:"usuario_id"`
	Usuario      User       `gorm:"foreignKey:UsuarioID" json:"usuario,omitempty"`
	TecnicoID    *uuid.UUID `gorm:"type:uuid" json:"tecnico_id"`
	Tecnico      *User      `gorm:"foreignKey:TecnicoID" json:"tecnico,omitempty"`
	Mensagens    []Mensagem `gorm:"foreignKey:ChamadoID" json:"mensagens,omitempty"`
	CriadoEm     time.Time  `gorm:"autoCreateTime" json:"criado_em"`
	AtualizadoEm time.Time  `gorm:"autoUpdateTime" json:"atualizado_em"`
}

func (c *Chamado) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	if c.Status == "" {
		c.Status = StatusAberto
	}
	return
}
