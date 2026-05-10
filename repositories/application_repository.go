package repositories

import (
	"job-portal/models"

	"gorm.io/gorm"
)

type ApplicationRepository interface {
	Create(application *models.Application) error
	Update(application *models.Application) error
	FindByID(id uint) (*models.Application, error)
	FindByJobID(jobID uint) ([]models.Application, error)
	FindByApplicantID(applicantID uint) ([]models.Application, error)
	FindByJobIDAndApplicantID(jobID, applicantID uint) (*models.Application, error)
}

type applicationRepository struct {
	db *gorm.DB
}

func NewApplicationRepository(db *gorm.DB) ApplicationRepository {
	return &applicationRepository{db: db}
}

func (r *applicationRepository) Create(application *models.Application) error {
	return r.db.Create(application).Error
}

func (r *applicationRepository) Update(application *models.Application) error {
	return r.db.Save(application).Error
}

func (r *applicationRepository) FindByID(id uint) (*models.Application, error) {
	var application models.Application
	if err := r.db.Preload("Applicant").Preload("Job").First(&application, id).Error; err != nil {
		return nil, err
	}
	return &application, nil
}

func (r *applicationRepository) FindByJobID(jobID uint) ([]models.Application, error) {
	var applications []models.Application
	if err := r.db.Where("job_id = ?", jobID).Preload("Applicant").Find(&applications).Error; err != nil {
		return nil, err
	}
	return applications, nil
}

func (r *applicationRepository) FindByApplicantID(applicantID uint) ([]models.Application, error) {
	var applications []models.Application
	if err := r.db.Where("applicant_id = ?", applicantID).Preload("Job").Preload("Job.Company").Find(&applications).Error; err != nil {
		return nil, err
	}
	return applications, nil
}

func (r *applicationRepository) FindByJobIDAndApplicantID(jobID, applicantID uint) (*models.Application, error) {
	var application models.Application
	if err := r.db.Where("job_id = ? AND applicant_id = ?", jobID, applicantID).First(&application).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &application, nil
}
