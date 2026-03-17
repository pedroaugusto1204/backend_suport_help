package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Mensagem struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	ChamadoID uuid.UUID `gorm:"type:uuid;not null" json:"chamado_id"`
	UsuarioID uuid.UUID `gorm:"type:uuid;not null" json:"usuario_id"`
	Usuario   User      `gorm:"foreignKey:UsuarioID" json:"usuario,omitempty"`
	Mensagem  string    `gorm:"type:text;not null" json:"mensagem"`
	Lida      bool      `gorm:"default:false" json:"lida"`
	CriadoEm  time.Time `gorm:"autoCreateTime" json:"criado_em"`
}

func (m *Mensagem) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return
}
