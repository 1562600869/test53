package repositories

import (
	"job-portal/models"

	"gorm.io/gorm"
)

type ApplicantRepository interface {
	Create(applicant *models.Applicant) error
	FindByUserID(userID uint) (*models.Applicant, error)
	AddFavorite(applicantID, jobID uint) error
	RemoveFavorite(applicantID, jobID uint) error
	GetFavorites(applicantID uint) ([]models.Job, error)
	IsFavorited(applicantID, jobID uint) (bool, error)
}

type applicantRepository struct {
	db *gorm.DB
}

func NewApplicantRepository(db *gorm.DB) ApplicantRepository {
	return &applicantRepository{db: db}
}

func (r *applicantRepository) Create(applicant *models.Applicant) error {
	return r.db.Create(applicant).Error
}

func (r *applicantRepository) FindByUserID(userID uint) (*models.Applicant, error) {
	var applicant models.Applicant
	if err := r.db.Where("user_id = ?", userID).First(&applicant).Error; err != nil {
		return nil, err
	}
	return &applicant, nil
}

func (r *applicantRepository) AddFavorite(applicantID, jobID uint) error {
	var applicant models.Applicant
	if err := r.db.First(&applicant, applicantID).Error; err != nil {
		return err
	}

	var job models.Job
	if err := r.db.First(&job, jobID).Error; err != nil {
		return err
	}

	return r.db.Model(&applicant).Association("Favorites").Append(&job)
}

func (r *applicantRepository) RemoveFavorite(applicantID, jobID uint) error {
	var applicant models.Applicant
	if err := r.db.First(&applicant, applicantID).Error; err != nil {
		return err
	}

	var job models.Job
	if err := r.db.First(&job, jobID).Error; err != nil {
		return err
	}

	return r.db.Model(&applicant).Association("Favorites").Delete(&job)
}

func (r *applicantRepository) GetFavorites(applicantID uint) ([]models.Job, error) {
	var applicant models.Applicant
	if err := r.db.First(&applicant, applicantID).Error; err != nil {
		return nil, err
	}

	var jobs []models.Job
	if err := r.db.Model(&applicant).Association("Favorites").Find(&jobs); err != nil {
		return nil, err
	}

	return jobs, nil
}

func (r *applicantRepository) IsFavorited(applicantID, jobID uint) (bool, error) {
	var applicant models.Applicant
	if err := r.db.First(&applicant, applicantID).Error; err != nil {
		return false, err
	}

	count := r.db.Model(&applicant).Where("id = ?", jobID).Association("Favorites").Count()
	return count > 0, nil
}
