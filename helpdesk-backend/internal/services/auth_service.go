package services

import (
	"errors"

	"helpdesk-backend/internal/models"
	"helpdesk-backend/internal/repositories"
	"helpdesk-backend/pkg/auth"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(nome, email, senha string, tipo models.TipoUsuario) (string, *models.User, error)
	Login(email, senha string) (string, *models.User, error)
}

type authService struct {
	userRepo repositories.UserRepository
}

func NewAuthService(repo repositories.UserRepository) AuthService {
	return &authService{userRepo: repo}
}

func (s *authService) Register(nome, email, senha string, tipo models.TipoUsuario) (string, *models.User, error) {
	// Verifica se user já existe
	existingUser, _ := s.userRepo.FindByEmail(email)
	if existingUser != nil {
		return "", nil, errors.New("email já cadastrado")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(senha), 12)
	if err != nil {
		return "", nil, err
	}

	if tipo == "" {
		tipo = models.TipoUsuarioComum
	}

	user := &models.User{
		Nome:      nome,
		Email:     email,
		SenhaHash: string(hash),
		Tipo:      tipo,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return "", nil, err
	}

	token, err := auth.GenerateToken(user.ID, string(user.Tipo))
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *authService) Login(email, senha string) (string, *models.User, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", nil, errors.New("credenciais inválidas")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.SenhaHash), []byte(senha))
	if err != nil {
		return "", nil, errors.New("credenciais inválidas")
	}

	token, err := auth.GenerateToken(user.ID, string(user.Tipo))
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}
