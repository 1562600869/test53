package services

import (
	"testing"

	"job-portal/models"

	"github.com/stretchr/testify/assert"
)

type mockApplicantRepo struct {
	applicant *models.Applicant
	jobs      []models.Job
	err       error
}

func (m *mockApplicantRepo) Create(applicant *models.Applicant) error {
	return m.err
}

func (m *mockApplicantRepo) FindByUserID(userID uint) (*models.Applicant, error) {
	return m.applicant, m.err
}

func (m *mockApplicantRepo) AddFavorite(applicantID, jobID uint) error {
	return m.err
}

func (m *mockApplicantRepo) RemoveFavorite(applicantID, jobID uint) error {
	return m.err
}

func (m *mockApplicantRepo) GetFavorites(applicantID uint) ([]models.Job, error) {
	return m.jobs, m.err
}

func (m *mockApplicantRepo) IsFavorited(applicantID, jobID uint) (bool, error) {
	return false, m.err
}

func TestApplyForJob_Success(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	job := &models.Job{
		ID:        1,
		CompanyID: 1,
		Title:     "Software Engineer",
		Status:    models.JobStatusActive,
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant}
	jobRepo := &mockJobRepo{job: job}
	applicationRepo := &mockApplicationRepo{}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	application, err := service.ApplyForJob(1, 1, "My resume text")

	assert.NoError(t, err)
	assert.NotNil(t, application)
	assert.Equal(t, applicant.ID, application.ApplicantID)
	assert.Equal(t, job.ID, application.JobID)
	assert.Equal(t, "My resume text", application.ResumeText)
	assert.Equal(t, models.StatusPending, application.Status)
}

func TestApplyForJob_JobNotActive(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	job := &models.Job{
		ID:        1,
		CompanyID: 1,
		Title:     "Software Engineer",
		Status:    models.JobStatusInactive,
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant}
	jobRepo := &mockJobRepo{job: job}
	applicationRepo := &mockApplicationRepo{}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	_, err := service.ApplyForJob(1, 1, "My resume text")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not active")
}

func TestApplyForJob_AlreadyApplied(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	job := &models.Job{
		ID:        1,
		CompanyID: 1,
		Title:     "Software Engineer",
		Status:    models.JobStatusActive,
	}

	existingApplication := &models.Application{
		ID:          1,
		ApplicantID: applicant.ID,
		JobID:       job.ID,
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant}
	jobRepo := &mockJobRepo{job: job}
	applicationRepo := &mockApplicationRepo{application: existingApplication}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	_, err := service.ApplyForJob(1, 1, "My resume text")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already applied")
}

func TestAddFavorite_Success(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	job := &models.Job{
		ID:        1,
		CompanyID: 1,
		Title:     "Software Engineer",
		Status:    models.JobStatusActive,
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant}
	jobRepo := &mockJobRepo{job: job}
	applicationRepo := &mockApplicationRepo{}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	err := service.AddFavorite(1, 1)

	assert.NoError(t, err)
}

func TestAddFavorite_JobNotActive(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	job := &models.Job{
		ID:        1,
		CompanyID: 1,
		Title:     "Software Engineer",
		Status:    models.JobStatusInactive,
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant}
	jobRepo := &mockJobRepo{job: job}
	applicationRepo := &mockApplicationRepo{}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	err := service.AddFavorite(1, 1)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not active")
}

func TestRemoveFavorite_Success(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant}
	jobRepo := &mockJobRepo{}
	applicationRepo := &mockApplicationRepo{}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	err := service.RemoveFavorite(1, 1)

	assert.NoError(t, err)
}

func TestGetFavorites_Success(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	favorites := []models.Job{
		{
			ID:        1,
			CompanyID: 1,
			Title:     "Software Engineer",
		},
		{
			ID:        2,
			CompanyID: 1,
			Title:     "Product Manager",
		},
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant, jobs: favorites}
	jobRepo := &mockJobRepo{}
	applicationRepo := &mockApplicationRepo{}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	result, err := service.GetFavorites(1)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Software Engineer", result[0].Title)
	assert.Equal(t, "Product Manager", result[1].Title)
}

func TestSearchJobs_Success(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	jobs := []models.Job{
		{
			ID:        1,
			CompanyID: 1,
			Title:     "Senior Go Engineer",
			City:      "Beijing",
			MinSalary: 25000,
			MaxSalary: 40000,
			JobType:   models.JobTypeFullTime,
			Status:    models.JobStatusActive,
		},
		{
			ID:        2,
			CompanyID: 1,
			Title:     "Go Developer",
			City:      "Shanghai",
			MinSalary: 20000,
			MaxSalary: 30000,
			JobType:   models.JobTypeFullTime,
			Status:    models.JobStatusActive,
		},
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant}
	jobRepo := &mockJobRepo{jobs: jobs}
	applicationRepo := &mockApplicationRepo{}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	result, err := service.SearchJobs("Go", "Beijing", "full_time", 20000, 50000)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestGetMyApplications_Success(t *testing.T) {
	applicant := &models.Applicant{
		ID:     1,
		UserID: 1,
		Name:   "Test Applicant",
	}

	applications := []models.Application{
		{
			ID:          1,
			ApplicantID: 1,
			JobID:       1,
			Status:      models.StatusPending,
		},
		{
			ID:          2,
			ApplicantID: 1,
			JobID:       2,
			Status:      models.StatusInterview,
		},
	}

	applicantRepo := &mockApplicantRepo{applicant: applicant}
	jobRepo := &mockJobRepo{}
	applicationRepo := &mockApplicationRepo{applications: applications}

	service := NewApplicantService(applicantRepo, jobRepo, applicationRepo)

	result, err := service.GetMyApplications(1)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, models.StatusPending, result[0].Status)
	assert.Equal(t, models.StatusInterview, result[1].Status)
}
