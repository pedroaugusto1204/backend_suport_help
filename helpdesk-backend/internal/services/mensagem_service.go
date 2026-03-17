package services

import (
	"errors"

	"github.com/google/uuid"
	"helpdesk-backend/internal/models"
	"helpdesk-backend/internal/repositories"
)

type MensagemService interface {
	Create(mensagem *models.Mensagem, chamadoID, userID, tipo string) error
	FindByChamadoID(chamadoID, userID, tipo string) ([]models.Mensagem, error)
	MarkRead(chamadoID, userID string) error
}

type mensagemService struct {
	msgRepo     repositories.MensagemRepository
	chamadoRepo repositories.ChamadoRepository
}

func NewMensagemService(mRepo repositories.MensagemRepository, cRepo repositories.ChamadoRepository) MensagemService {
	return &mensagemService{
		msgRepo:     mRepo,
		chamadoRepo: cRepo,
	}
}

func (s *mensagemService) canAccessChamado(chamado *models.Chamado, userID, tipo string) bool {
	if tipo == string(models.TipoUsuarioTecnico) {
		return true
	}
	return chamado.UsuarioID.String() == userID
}

func (s *mensagemService) Create(mensagem *models.Mensagem, chamadoID, userID, tipo string) error {
	chamado, err := s.chamadoRepo.FindByID(chamadoID)
	if err != nil {
		return err
	}

	if !s.canAccessChamado(chamado, userID, tipo) {
		return errors.New("você não tem permissão para enviar mensagens neste chamado")
	}

	if chamado.Status == models.StatusFechado {
		return errors.New("não é possível adicionar mensagens a um chamado fechado")
	}

	// Atribuição automática se for técnico
	if tipo == string(models.TipoUsuarioTecnico) {
		if chamado.TecnicoID == nil || chamado.Status == models.StatusAberto {
			uID, _ := uuid.Parse(userID)
			chamado.TecnicoID = &uID
			chamado.Status = models.StatusEmAndamento
			s.chamadoRepo.Update(chamado)
		}
	}

	return s.msgRepo.Create(mensagem)
}

func (s *mensagemService) FindByChamadoID(chamadoID, userID, tipo string) ([]models.Mensagem, error) {
	chamado, err := s.chamadoRepo.FindByID(chamadoID)
	if err != nil {
		return nil, err
	}

	if !s.canAccessChamado(chamado, userID, tipo) {
		return nil, errors.New("você não tem permissão para ver mensagens deste chamado")
	}

	return s.msgRepo.FindByChamadoID(chamadoID)
}

func (s *mensagemService) MarkRead(chamadoID, userID string) error {
	return s.msgRepo.MarkAsRead(chamadoID, userID)
}
