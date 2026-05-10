package services

import (
	"errors"

	"job-portal/models"
	"job-portal/repositories"
)

type ApplicantService interface {
	GetApplicantByUserID(userID uint) (*models.Applicant, error)
	SearchJobs(keyword, city, jobType string, minSalary, maxSalary int) ([]models.Job, error)
	AddFavorite(userID uint, jobID uint) error
	RemoveFavorite(userID uint, jobID uint) error
	GetFavorites(userID uint) ([]models.Job, error)
	ApplyForJob(userID uint, jobID uint, resumeText string) (*models.Application, error)
	GetMyApplications(userID uint) ([]models.Application, error)
}

type applicantService struct {
	applicantRepo   repositories.ApplicantRepository
	jobRepo         repositories.JobRepository
	applicationRepo repositories.ApplicationRepository
}

func NewApplicantService(
	applicantRepo repositories.ApplicantRepository,
	jobRepo repositories.JobRepository,
	applicationRepo repositories.ApplicationRepository,
) ApplicantService {
	return &applicantService{
		applicantRepo:   applicantRepo,
		jobRepo:         jobRepo,
		applicationRepo: applicationRepo,
	}
}

func (s *applicantService) GetApplicantByUserID(userID uint) (*models.Applicant, error) {
	return s.applicantRepo.FindByUserID(userID)
}

func (s *applicantService) SearchJobs(keyword, city, jobType string, minSalary, maxSalary int) ([]models.Job, error) {
	return s.jobRepo.SearchJobs(keyword, city, jobType, minSalary, maxSalary)
}

func (s *applicantService) AddFavorite(userID uint, jobID uint) error {
	applicant, err := s.applicantRepo.FindByUserID(userID)
	if err != nil {
		return err
	}

	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return err
	}

	if job.Status != models.JobStatusActive {
		return errors.New("job is not active")
	}

	isFavorited, err := s.applicantRepo.IsFavorited(applicant.ID, jobID)
	if err != nil {
		return err
	}
	if isFavorited {
		return errors.New("job already favorited")
	}

	return s.applicantRepo.AddFavorite(applicant.ID, jobID)
}

func (s *applicantService) RemoveFavorite(userID uint, jobID uint) error {
	applicant, err := s.applicantRepo.FindByUserID(userID)
	if err != nil {
		return err
	}

	return s.applicantRepo.RemoveFavorite(applicant.ID, jobID)
}

func (s *applicantService) GetFavorites(userID uint) ([]models.Job, error) {
	applicant, err := s.applicantRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	return s.applicantRepo.GetFavorites(applicant.ID)
}

func (s *applicantService) ApplyForJob(userID uint, jobID uint, resumeText string) (*models.Application, error) {
	applicant, err := s.applicantRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return nil, err
	}

	if job.Status != models.JobStatusActive {
		return nil, errors.New("job is not active")
	}

	existingApp, err := s.applicationRepo.FindByJobIDAndApplicantID(jobID, applicant.ID)
	if err != nil {
		return nil, err
	}
	if existingApp != nil {
		return nil, errors.New("you have already applied for this job")
	}

	application := &models.Application{
		ApplicantID: applicant.ID,
		JobID:       jobID,
		ResumeText:  resumeText,
		Status:      models.StatusPending,
	}

	if err := s.applicationRepo.Create(application); err != nil {
		return nil, err
	}

	return application, nil
}

func (s *applicantService) GetMyApplications(userID uint) ([]models.Application, error) {
	applicant, err := s.applicantRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	return s.applicationRepo.FindByApplicantID(applicant.ID)
}
