package migrate

import (
	"errors"

	"job-portal/models"
	"job-portal/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func AutoMigrate() error {
	db := utils.GetDB()

	if err := db.AutoMigrate(
		&models.User{},
		&models.Company{},
		&models.Applicant{},
		&models.Job{},
		&models.Application{},
	); err != nil {
		return err
	}

	if err := addFullTextIndex(db); err != nil {
		return err
	}

	return nil
}

func addFullTextIndex(db *gorm.DB) error {
	var count int64
	db.Raw(`
		SELECT COUNT(*) 
		FROM information_schema.statistics 
		WHERE table_schema = DATABASE() 
		AND table_name = 'jobs' 
		AND index_name = 'idx_jobs_fts'
	`).Scan(&count)

	if count == 0 {
		if err := db.Exec(`
			CREATE FULLTEXT INDEX idx_jobs_fts 
			ON jobs(title, description, requirements)
		`).Error; err != nil {
			return err
		}
	}
	return nil
}

func Seed() error {
	db := utils.GetDB()

	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		return nil
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		password, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		companyUser := models.User{
			Email:    "company@example.com",
			Password: string(password),
			Role:     models.RoleCompany,
		}
		if err := tx.Create(&companyUser).Error; err != nil {
			return err
		}

		company := models.Company{
			UserID:      companyUser.ID,
			Name:        "科技有限公司",
			Description: "专注于创新科技解决方案",
			Website:     "https://example.com",
			Industry:    "互联网",
		}
		if err := tx.Create(&company).Error; err != nil {
			return err
		}

		applicantUser1 := models.User{
			Email:    "applicant1@example.com",
			Password: string(password),
			Role:     models.RoleApplicant,
		}
		if err := tx.Create(&applicantUser1).Error; err != nil {
			return err
		}

		applicant1 := models.Applicant{
			UserID: applicantUser1.ID,
			Name:   "张三",
			Phone:  "13800138001",
			Resume: "5年后端开发经验",
			Skills: "Go, Python, MySQL",
		}
		if err := tx.Create(&applicant1).Error; err != nil {
			return err
		}

		applicantUser2 := models.User{
			Email:    "applicant2@example.com",
			Password: string(password),
			Role:     models.RoleApplicant,
		}
		if err := tx.Create(&applicantUser2).Error; err != nil {
			return err
		}

		applicant2 := models.Applicant{
			UserID: applicantUser2.ID,
			Name:   "李四",
			Phone:  "13800138002",
			Resume: "3年前端开发经验",
			Skills: "React, Vue, JavaScript",
		}
		if err := tx.Create(&applicant2).Error; err != nil {
			return err
		}

		jobs := []models.Job{
			{
				CompanyID:    company.ID,
				Title:        "高级后端工程师",
				Description:  "负责公司核心系统的设计与开发",
				Requirements: "5年以上后端开发经验，精通Go语言",
				City:         "北京",
				MinSalary:    25000,
				MaxSalary:    40000,
				JobType:      models.JobTypeFullTime,
				Status:       models.JobStatusActive,
			},
			{
				CompanyID:    company.ID,
				Title:        "前端开发工程师",
				Description:  "负责公司产品的前端开发",
				Requirements: "3年以上前端开发经验",
				City:         "上海",
				MinSalary:    15000,
				MaxSalary:    25000,
				JobType:      models.JobTypeFullTime,
				Status:       models.JobStatusActive,
			},
			{
				CompanyID:    company.ID,
				Title:        "产品经理",
				Description:  "负责产品规划和需求分析",
				Requirements: "3年以上产品经理经验",
				City:         "深圳",
				MinSalary:    20000,
				MaxSalary:    35000,
				JobType:      models.JobTypeFullTime,
				Status:       models.JobStatusActive,
			},
			{
				CompanyID:    company.ID,
				Title:        "实习生 - 软件工程师",
				Description:  "参与项目开发，学习成长",
				Requirements: "在校大学生，计算机相关专业",
				City:         "北京",
				MinSalary:    3000,
				MaxSalary:    6000,
				JobType:      models.JobTypeIntern,
				Status:       models.JobStatusActive,
			},
			{
				CompanyID:    company.ID,
				Title:        "技术支持（兼职）",
				Description:  "提供技术支持服务",
				Requirements: "有相关经验者优先",
				City:         "杭州",
				MinSalary:    5000,
				MaxSalary:    10000,
				JobType:      models.JobTypePartTime,
				Status:       models.JobStatusActive,
			},
		}

		for _, job := range jobs {
			if err := tx.Create(&job).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return errors.New("seed failed")
	}

	return nil
}
