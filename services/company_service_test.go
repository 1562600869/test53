package services

import (
	"testing"

	"job-portal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setupMockDB() (*gorm.DB, sqlmock.Sqlmock, error) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, err
	}

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	return gormDB, mock, nil
}

type mockCompanyRepo struct {
	company *models.Company
	err     error
}

func (m *mockCompanyRepo) Create(company *models.Company) error {
	return m.err
}

func (m *mockCompanyRepo) FindByUserID(userID uint) (*models.Company, error) {
	return m.company, m.err
}

type mockJobRepo struct {
	job  *models.Job
	jobs []models.Job
	err  error
}

func (m *mockJobRepo) Create(job *models.Job) error {
	return m.err
}

func (m *mockJobRepo) Update(job *models.Job) error {
	return m.err
}

func (m *mockJobRepo) FindByID(id uint) (*models.Job, error) {
	return m.job, m.err
}

func (m *mockJobRepo) FindByIDWithCompany(id uint) (*models.Job, error) {
	return m.job, m.err
}

func (m *mockJobRepo) FindByCompanyID(companyID uint) ([]models.Job, error) {
	return m.jobs, m.err
}

func (m *mockJobRepo) SearchJobs(keyword, city, jobType string, minSalary, maxSalary int) ([]models.Job, error) {
	return m.jobs, m.err
}

func (m *mockJobRepo) GetHotJobs() ([]models.Job, error) {
	return m.jobs, m.err
}

type mockApplicationRepo struct {
	application  *models.Application
	applications []models.Application
	err          error
}

func (m *mockApplicationRepo) Create(application *models.Application) error {
	return m.err
}

func (m *mockApplicationRepo) Update(application *models.Application) error {
	return m.err
}

func (m *mockApplicationRepo) FindByID(id uint) (*models.Application, error) {
	return m.application, m.err
}

func (m *mockApplicationRepo) FindByJobID(jobID uint) ([]models.Application, error) {
	return m.applications, m.err
}

func (m *mockApplicationRepo) FindByApplicantID(applicantID uint) ([]models.Application, error) {
	return m.applications, m.err
}

func (m *mockApplicationRepo) FindByJobIDAndApplicantID(jobID, applicantID uint) (*models.Application, error) {
	return m.application, m.err
}

func TestCreateJob(t *testing.T) {
	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{}
	applicationRepo := &mockApplicationRepo{}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	job := &models.Job{
		Title:     "Software Engineer",
		City:      "Beijing",
		MinSalary: 20000,
		MaxSalary: 35000,
	}

	createdJob, err := service.CreateJob(1, job)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), createdJob.CompanyID)
	assert.Equal(t, models.JobStatusActive, createdJob.Status)
	assert.Equal(t, "Software Engineer", createdJob.Title)
}

func TestUpdateJob_Success(t *testing.T) {
	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
	}

	existingJob := &models.Job{
		ID:        1,
		CompanyID: 1,
		Title:     "Old Title",
		Status:    models.JobStatusActive,
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{job: existingJob}
	applicationRepo := &mockApplicationRepo{}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	updates := &models.Job{
		Title:  "New Title",
		City:   "Shanghai",
	}

	updatedJob, err := service.UpdateJob(1, 1, updates)

	assert.NoError(t, err)
	assert.Equal(t, "New Title", updatedJob.Title)
	assert.Equal(t, "Shanghai", updatedJob.City)
}

func TestUpdateJob_Unauthorized(t *testing.T) {
	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
	}

	existingJob := &models.Job{
		ID:        1,
		CompanyID: 2,
		Title:     "Job from another company",
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{job: existingJob}
	applicationRepo := &mockApplicationRepo{}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	updates := &models.Job{
		Title: "New Title",
	}

	_, err := service.UpdateJob(1, 1, updates)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestDeactivateJob_Success(t *testing.T) {
	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
	}

	existingJob := &models.Job{
		ID:        1,
		CompanyID: 1,
		Status:    models.JobStatusActive,
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{job: existingJob}
	applicationRepo := &mockApplicationRepo{}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	err := service.DeactivateJob(1, 1)

	assert.NoError(t, err)
	assert.Equal(t, models.JobStatusInactive, existingJob.Status)
}

func TestGetApplicationsByJobID_Success(t *testing.T) {
	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
	}

	existingJob := &models.Job{
		ID:        1,
		CompanyID: 1,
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
			ApplicantID: 2,
			JobID:       1,
			Status:      models.StatusScreeningPass,
		},
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{job: existingJob}
	applicationRepo := &mockApplicationRepo{applications: applications}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	result, err := service.GetApplicationsByJobID(1, 1)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestUpdateApplicationStatus_Success(t *testing.T) {
	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
	}

	application := &models.Application{
		ID:          1,
		ApplicantID: 1,
		JobID:       1,
		Status:      models.StatusPending,
	}

	job := &models.Job{
		ID:        1,
		CompanyID: 1,
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{job: job}
	applicationRepo := &mockApplicationRepo{application: application}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	result, err := service.UpdateApplicationStatus(1, 1, models.StatusInterview)

	assert.NoError(t, err)
	assert.Equal(t, models.StatusInterview, result.Status)
}

func TestUpdateApplicationStatus_Unauthorized(t *testing.T) {
	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
	}

	application := &models.Application{
		ID:          1,
		ApplicantID: 1,
		JobID:       1,
	}

	job := &models.Job{
		ID:        1,
		CompanyID: 2,
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{job: job}
	applicationRepo := &mockApplicationRepo{application: application}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	_, err := service.UpdateApplicationStatus(1, 1, models.StatusOffer)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestCreateJob_WithSqlMock(t *testing.T) {
	_, mock, err := setupMockDB()
	if err != nil {
		t.Fatalf("failed to setup mock db: %v", err)
	}

	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{}
	applicationRepo := &mockApplicationRepo{}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	job := &models.Job{
		Title:        "Senior Backend Engineer",
		Description:  "Backend development",
		Requirements: "Go experience",
		City:         "Beijing",
		MinSalary:    25000,
		MaxSalary:    40000,
		JobType:      models.JobTypeFullTime,
	}

	result, err := service.CreateJob(1, job)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, company.ID, result.CompanyID)
	assert.Equal(t, models.JobStatusActive, result.Status)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestGetApplicationsByJobID_WithMockRepo(t *testing.T) {
	company := &models.Company{
		ID:     1,
		UserID: 1,
		Name:   "Test Company",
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
			ApplicantID: 2,
			JobID:       1,
			Status:      models.StatusScreeningPass,
		},
	}

	companyRepo := &mockCompanyRepo{company: company}
	jobRepo := &mockJobRepo{
		job: &models.Job{ID: 1, CompanyID: 1},
	}
	applicationRepo := &mockApplicationRepo{applications: applications}

	service := NewCompanyService(companyRepo, jobRepo, applicationRepo)

	result, err := service.GetApplicationsByJobID(1, 1)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result, 2)
	assert.Equal(t, models.StatusPending, result[0].Status)
	assert.Equal(t, models.StatusScreeningPass, result[1].Status)
}
