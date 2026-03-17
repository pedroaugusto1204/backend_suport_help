package repositories

import (
	"errors"

	"helpdesk-backend/internal/models"
	"gorm.io/gorm"
)

type ChamadoRepository interface {
	Create(chamado *models.Chamado) error
	FindByID(id string) (*models.Chamado, error)
	FindAll(status, prioridade, categoria string) ([]models.Chamado, error)
	FindByUsuarioID(usuarioID string, status, prioridade, categoria string) ([]models.Chamado, error)
	Update(chamado *models.Chamado) error
}

type chamadoRepository struct {
	db *gorm.DB
}

func NewChamadoRepository(db *gorm.DB) ChamadoRepository {
	return &chamadoRepository{db}
}

func (r *chamadoRepository) Create(chamado *models.Chamado) error {
	return r.db.Create(chamado).Error
}

func (r *chamadoRepository) FindByID(id string) (*models.Chamado, error) {
	var chamado models.Chamado
	err := r.db.Preload("Mensagens").Preload("Mensagens.Usuario").Preload("Usuario").Preload("Tecnico").First(&chamado, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("chamado não encontrado")
		}
		return nil, err
	}
	return &chamado, nil
}

func applyFilters(query *gorm.DB, status, prioridade, categoria string) *gorm.DB {
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if prioridade != "" {
		query = query.Where("prioridade = ?", prioridade)
	}
	if categoria != "" {
		query = query.Where("categoria = ?", categoria)
	}
	return query
}

func (r *chamadoRepository) FindAll(status, prioridade, categoria string) ([]models.Chamado, error) {
	var chamados []models.Chamado
	query := applyFilters(r.db, status, prioridade, categoria)
	err := query.Preload("Mensagens").Preload("Usuario").Preload("Tecnico").Order("criado_em desc").Find(&chamados).Error
	return chamados, err
}

func (r *chamadoRepository) FindByUsuarioID(usuarioID string, status, prioridade, categoria string) ([]models.Chamado, error) {
	var chamados []models.Chamado
	query := r.db.Where("usuario_id = ?", usuarioID)
	query = applyFilters(query, status, prioridade, categoria)
	err := query.Preload("Mensagens").Preload("Usuario").Preload("Tecnico").Order("criado_em desc").Find(&chamados).Error
	return chamados, err
}

func (r *chamadoRepository) Update(chamado *models.Chamado) error {
	return r.db.Save(chamado).Error
}
