package services

import (
	"errors"

	"job-portal/models"
	"job-portal/repositories"
)

type CompanyService interface {
	GetCompanyByUserID(userID uint) (*models.Company, error)
	CreateJob(userID uint, job *models.Job) (*models.Job, error)
	UpdateJob(userID uint, jobID uint, updates *models.Job) (*models.Job, error)
	DeactivateJob(userID uint, jobID uint) error
	GetApplicationsByJobID(userID uint, jobID uint) ([]models.Application, error)
	UpdateApplicationStatus(userID uint, applicationID uint, status models.ApplicationStatus) (*models.Application, error)
}

type companyService struct {
	companyRepo     repositories.CompanyRepository
	jobRepo         repositories.JobRepository
	applicationRepo repositories.ApplicationRepository
}

func NewCompanyService(
	companyRepo repositories.CompanyRepository,
	jobRepo repositories.JobRepository,
	applicationRepo repositories.ApplicationRepository,
) CompanyService {
	return &companyService{
		companyRepo:     companyRepo,
		jobRepo:         jobRepo,
		applicationRepo: applicationRepo,
	}
}

func (s *companyService) GetCompanyByUserID(userID uint) (*models.Company, error) {
	return s.companyRepo.FindByUserID(userID)
}

func (s *companyService) CreateJob(userID uint, job *models.Job) (*models.Job, error) {
	company, err := s.companyRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	job.CompanyID = company.ID
	job.Status = models.JobStatusActive

	if err := s.jobRepo.Create(job); err != nil {
		return nil, err
	}

	return job, nil
}

func (s *companyService) UpdateJob(userID uint, jobID uint, updates *models.Job) (*models.Job, error) {
	company, err := s.companyRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return nil, err
	}

	if job.CompanyID != company.ID {
		return nil, errors.New("unauthorized: job does not belong to your company")
	}

	if updates.Title != "" {
		job.Title = updates.Title
	}
	if updates.Description != "" {
		job.Description = updates.Description
	}
	if updates.Requirements != "" {
		job.Requirements = updates.Requirements
	}
	if updates.City != "" {
		job.City = updates.City
	}
	if updates.MinSalary > 0 {
		job.MinSalary = updates.MinSalary
	}
	if updates.MaxSalary > 0 {
		job.MaxSalary = updates.MaxSalary
	}
	if updates.JobType != "" {
		job.JobType = updates.JobType
	}

	if err := s.jobRepo.Update(job); err != nil {
		return nil, err
	}

	return job, nil
}

func (s *companyService) DeactivateJob(userID uint, jobID uint) error {
	company, err := s.companyRepo.FindByUserID(userID)
	if err != nil {
		return err
	}

	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return err
	}

	if job.CompanyID != company.ID {
		return errors.New("unauthorized: job does not belong to your company")
	}

	job.Status = models.JobStatusInactive
	return s.jobRepo.Update(job)
}

func (s *companyService) GetApplicationsByJobID(userID uint, jobID uint) ([]models.Application, error) {
	company, err := s.companyRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return nil, err
	}

	if job.CompanyID != company.ID {
		return nil, errors.New("unauthorized: job does not belong to your company")
	}

	return s.applicationRepo.FindByJobID(jobID)
}

func (s *companyService) UpdateApplicationStatus(userID uint, applicationID uint, status models.ApplicationStatus) (*models.Application, error) {
	company, err := s.companyRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	application, err := s.applicationRepo.FindByID(applicationID)
	if err != nil {
		return nil, err
	}

	job, err := s.jobRepo.FindByID(application.JobID)
	if err != nil {
		return nil, err
	}

	if job.CompanyID != company.ID {
		return nil, errors.New("unauthorized: application does not belong to your company")
	}

	application.Status = status
	if err := s.applicationRepo.Update(application); err != nil {
		return nil, err
	}

	return application, nil
}
