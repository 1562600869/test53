package repositories

import (
	"job-portal/models"

	"gorm.io/gorm"
)

type JobRepository interface {
	Create(job *models.Job) error
	Update(job *models.Job) error
	FindByID(id uint) (*models.Job, error)
	FindByIDWithCompany(id uint) (*models.Job, error)
	FindByCompanyID(companyID uint) ([]models.Job, error)
	SearchJobs(keyword, city, jobType string, minSalary, maxSalary int) ([]models.Job, error)
	GetHotJobs() ([]models.Job, error)
}

type jobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) JobRepository {
	return &jobRepository{db: db}
}

func (r *jobRepository) Create(job *models.Job) error {
	return r.db.Create(job).Error
}

func (r *jobRepository) Update(job *models.Job) error {
	return r.db.Save(job).Error
}

func (r *jobRepository) FindByID(id uint) (*models.Job, error) {
	var job models.Job
	if err := r.db.First(&job, id).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) FindByIDWithCompany(id uint) (*models.Job, error) {
	var job models.Job
	if err := r.db.Preload("Company").First(&job, id).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) FindByCompanyID(companyID uint) ([]models.Job, error) {
	var jobs []models.Job
	if err := r.db.Where("company_id = ?", companyID).Find(&jobs).Error; err != nil {
		return nil, err
	}
	return jobs, nil
}

func (r *jobRepository) SearchJobs(keyword, city, jobType string, minSalary, maxSalary int) ([]models.Job, error) {
	var jobs []models.Job
	query := r.db.Where("status = ?", models.JobStatusActive)

	if keyword != "" {
		query = query.Where(
			"MATCH(title, description, requirements) AGAINST(? IN NATURAL LANGUAGE MODE)",
			keyword,
		)
	}

	if city != "" {
		query = query.Where("city = ?", city)
	}

	if jobType != "" {
		query = query.Where("job_type = ?", jobType)
	}

	if minSalary > 0 {
		query = query.Where("min_salary >= ?", minSalary)
	}

	if maxSalary > 0 {
		query = query.Where("max_salary <= ?", maxSalary)
	}

	if err := query.Preload("Company").Find(&jobs).Error; err != nil {
		return nil, err
	}

	return jobs, nil
}

func (r *jobRepository) GetHotJobs() ([]models.Job, error) {
	var jobs []models.Job
	err := r.db.
		Select("jobs.*, COUNT(applications.id) as application_count").
		Joins("LEFT JOIN applications ON applications.job_id = jobs.id").
		Where("jobs.status = ?", models.JobStatusActive).
		Group("jobs.id").
		Order("application_count DESC").
		Preload("Company").
		Limit(10).
		Find(&jobs).Error
	
	if err != nil {
		return nil, err
	}
	
	return jobs, nil
}
