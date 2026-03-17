package services

import (
	"errors"

	"github.com/google/uuid"
	"helpdesk-backend/internal/models"
	"helpdesk-backend/internal/repositories"
)

type ChamadoService interface {
	Create(chamado *models.Chamado) error
	FindByID(id string) (*models.Chamado, error)
	GetChamados(userID, tipo, status, prioridade, categoria string) ([]models.Chamado, error)
	UpdateStatus(chamadoID, status string) error
	Assumir(chamadoID, tecnicoIDstr string) error
}

type chamadoService struct {
	chamadoRepo repositories.ChamadoRepository
}

func NewChamadoService(repo repositories.ChamadoRepository) ChamadoService {
	return &chamadoService{chamadoRepo: repo}
}

func (s *chamadoService) Create(chamado *models.Chamado) error {
	return s.chamadoRepo.Create(chamado)
}

func (s *chamadoService) FindByID(id string) (*models.Chamado, error) {
	return s.chamadoRepo.FindByID(id)
}

func (s *chamadoService) GetChamados(userID, tipo, status, prioridade, categoria string) ([]models.Chamado, error) {
	if tipo == string(models.TipoUsuarioTecnico) {
		return s.chamadoRepo.FindAll(status, prioridade, categoria)
	}
	return s.chamadoRepo.FindByUsuarioID(userID, status, prioridade, categoria)
}

func (s *chamadoService) UpdateStatus(chamadoID, status string) error {
	chamado, err := s.chamadoRepo.FindByID(chamadoID)
	if err != nil {
		return err
	}

	chamado.Status = models.Status(status)
	return s.chamadoRepo.Update(chamado)
}

func (s *chamadoService) Assumir(chamadoID, tecnicoIDstr string) error {
	chamado, err := s.chamadoRepo.FindByID(chamadoID)
	if err != nil {
		return err
	}

	if chamado.Status == models.StatusFechado || chamado.Status == models.StatusResolvido {
		return errors.New("chamado fechado/resolvido não pode ser assumido")
	}

	tecnicoID, err := uuid.Parse(tecnicoIDstr)
	if err != nil {
		return errors.New("ID de técnico inválido")
	}

	chamado.TecnicoID = &tecnicoID
	chamado.Status = models.StatusEmAndamento

	return s.chamadoRepo.Update(chamado)
}
