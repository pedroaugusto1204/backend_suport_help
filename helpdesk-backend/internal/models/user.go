package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TipoUsuario string

const (
	TipoUsuarioComum   TipoUsuario = "usuario"
	TipoUsuarioTecnico TipoUsuario = "tecnico"
)

type User struct {
	ID        uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	Nome      string      `gorm:"type:varchar(100);not null" json:"nome"`
	Email     string      `gorm:"type:varchar(150);uniqueIndex;not null" json:"email"`
	SenhaHash string      `gorm:"type:text;not null" json:"-"`
	Tipo      TipoUsuario `gorm:"type:varchar(20);default:'usuario'" json:"tipo"`
	CriadoEm  time.Time   `gorm:"autoCreateTime" json:"criado_em"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return
}
