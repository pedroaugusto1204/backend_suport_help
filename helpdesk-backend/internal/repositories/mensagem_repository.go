package repositories

import (
	"helpdesk-backend/internal/models"
	"gorm.io/gorm"
)

type MensagemRepository interface {
	Create(mensagem *models.Mensagem) error
	FindByChamadoID(chamadoID string) ([]models.Mensagem, error)
	MarkAsRead(chamadoID string, excludeUserID string) error
}

type mensagemRepository struct {
	db *gorm.DB
}

func NewMensagemRepository(db *gorm.DB) MensagemRepository {
	return &mensagemRepository{db}
}

func (r *mensagemRepository) Create(mensagem *models.Mensagem) error {
	return r.db.Create(mensagem).Error
}

func (r *mensagemRepository) FindByChamadoID(chamadoID string) ([]models.Mensagem, error) {
	var mensagens []models.Mensagem
	// Trazemos as mensagens de um chamado e incluimos autor (Usuario)
	err := r.db.Where("chamado_id = ?", chamadoID).Preload("Usuario").Order("criado_em asc").Find(&mensagens).Error
	return mensagens, err
}

func (r *mensagemRepository) MarkAsRead(chamadoID string, excludeUserID string) error {
	return r.db.Model(&models.Mensagem{}).
		Where("chamado_id = ? AND usuario_id != ? AND lida = ?", chamadoID, excludeUserID, false).
		Update("lida", true).Error
}
