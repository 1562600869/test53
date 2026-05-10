package services

import (
	"errors"

	"job-portal/models"
	"job-portal/repositories"
	"job-portal/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	RegisterCompany(email, password, name string) (*models.Company, string, error)
	RegisterApplicant(email, password, name, phone string) (*models.Applicant, string, error)
	Login(email, password string) (*models.User, string, error)
}

type authService struct {
	userRepo      repositories.UserRepository
	companyRepo   repositories.CompanyRepository
	applicantRepo repositories.ApplicantRepository
}

func NewAuthService(
	userRepo repositories.UserRepository,
	companyRepo repositories.CompanyRepository,
	applicantRepo repositories.ApplicantRepository,
) AuthService {
	return &authService{
		userRepo:      userRepo,
		companyRepo:   companyRepo,
		applicantRepo: applicantRepo,
	}
}

func (s *authService) RegisterCompany(email, password, name string) (*models.Company, string, error) {
	existingUser, err := s.userRepo.FindByEmail(email)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, "", err
	}
	if existingUser != nil {
		return nil, "", errors.New("email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user := &models.User{
		Email:    email,
		Password: string(hashedPassword),
		Role:     models.RoleCompany,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, "", err
	}

	company := &models.Company{
		UserID: user.ID,
		Name:   name,
	}

	if err := s.companyRepo.Create(company); err != nil {
		return nil, "", err
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, "", err
	}

	return company, token, nil
}

func (s *authService) RegisterApplicant(email, password, name, phone string) (*models.Applicant, string, error) {
	existingUser, err := s.userRepo.FindByEmail(email)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, "", err
	}
	if existingUser != nil {
		return nil, "", errors.New("email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user := &models.User{
		Email:    email,
		Password: string(hashedPassword),
		Role:     models.RoleApplicant,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, "", err
	}

	applicant := &models.Applicant{
		UserID: user.ID,
		Name:   name,
		Phone:  phone,
	}

	if err := s.applicantRepo.Create(applicant); err != nil {
		return nil, "", err
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, "", err
	}

	return applicant, token, nil
}

func (s *authService) Login(email, password string) (*models.User, string, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, "", errors.New("invalid email or password")
		}
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
