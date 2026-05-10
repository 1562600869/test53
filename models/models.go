package models

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleCompany   Role = "company"
	RoleApplicant Role = "applicant"
)

type ApplicationStatus string

const (
	StatusPending       ApplicationStatus = "pending"
	StatusScreeningPass ApplicationStatus = "screening_pass"
	StatusInterview     ApplicationStatus = "interview"
	StatusOffer         ApplicationStatus = "offer"
	StatusRejected      ApplicationStatus = "rejected"
)

type JobStatus string

const (
	JobStatusActive   JobStatus = "active"
	JobStatusInactive JobStatus = "inactive"
)

type JobType string

const (
	JobTypeFullTime JobType = "full_time"
	JobTypePartTime JobType = "part_time"
	JobTypeContract JobType = "contract"
	JobTypeIntern   JobType = "intern"
)

type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Email        string         `json:"email" gorm:"uniqueIndex;not null;size:255"`
	Password     string         `json:"-" gorm:"not null"`
	Role         Role           `json:"role" gorm:"size:20;not null"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type Company struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	UserID       uint           `json:"user_id" gorm:"uniqueIndex;not null"`
	Name         string         `json:"name" gorm:"not null;size:255"`
	Description  string         `json:"description" gorm:"type:text"`
	Website      string         `json:"website" gorm:"size:500"`
	Logo         string         `json:"logo" gorm:"size:500"`
	Industry     string         `json:"industry" gorm:"size:100"`
	User         User           `json:"-" gorm:"foreignKey:UserID"`
	Jobs         []Job          `json:"jobs,omitempty" gorm:"foreignKey:CompanyID"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type Applicant struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	UserID       uint           `json:"user_id" gorm:"uniqueIndex;not null"`
	Name         string         `json:"name" gorm:"not null;size:100"`
	Phone        string         `json:"phone" gorm:"size:20"`
	Resume       string         `json:"resume" gorm:"type:text"`
	Skills       string         `json:"skills" gorm:"type:text"`
	User         User           `json:"-" gorm:"foreignKey:UserID"`
	Applications []Application  `json:"applications,omitempty" gorm:"foreignKey:ApplicantID"`
	Favorites    []Job          `json:"favorites,omitempty" gorm:"many2many:applicant_favorites;"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type Job struct {
	ID           uint              `json:"id" gorm:"primaryKey"`
	CompanyID    uint              `json:"company_id" gorm:"not null;index"`
	Title        string            `json:"title" gorm:"not null;size:255"`
	Description  string            `json:"description" gorm:"type:text"`
	Requirements string            `json:"requirements" gorm:"type:text"`
	City         string            `json:"city" gorm:"size:100;index"`
	MinSalary    int               `json:"min_salary" gorm:"not null;default:0"`
	MaxSalary    int               `json:"max_salary" gorm:"not null;default:0"`
	JobType      JobType           `json:"job_type" gorm:"size:20;not null;default:'full_time';index"`
	Status       JobStatus         `json:"status" gorm:"size:20;not null;default:'active';index"`
	Applications []Application     `json:"applications,omitempty" gorm:"foreignKey:JobID"`
	Company      Company           `json:"company,omitempty" gorm:"foreignKey:CompanyID"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	DeletedAt    gorm.DeletedAt    `json:"-" gorm:"index"`
}

type Application struct {
	ID            uint              `json:"id" gorm:"primaryKey"`
	ApplicantID   uint              `json:"applicant_id" gorm:"not null;index"`
	JobID         uint              `json:"job_id" gorm:"not null;index"`
	ResumeText    string            `json:"resume_text" gorm:"type:text"`
	Status        ApplicationStatus `json:"status" gorm:"size:30;not null;default:'pending';index"`
	Applicant     Applicant         `json:"applicant,omitempty" gorm:"foreignKey:ApplicantID"`
	Job           Job               `json:"job,omitempty" gorm:"foreignKey:JobID"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	DeletedAt     gorm.DeletedAt    `json:"-" gorm:"index"`
}

func (Job) TableName() string {
	return "jobs"
}
