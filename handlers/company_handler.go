package handlers

import (
	"strconv"

	"job-portal/models"
	"job-portal/services"
	"job-portal/utils"

	"github.com/gin-gonic/gin"
)

type CompanyHandler struct {
	companyService services.CompanyService
}

func NewCompanyHandler(companyService services.CompanyService) *CompanyHandler {
	return &CompanyHandler{companyService: companyService}
}

type CreateJobRequest struct {
	Title        string         `json:"title" binding:"required"`
	Description  string         `json:"description"`
	Requirements string         `json:"requirements"`
	City         string         `json:"city" binding:"required"`
	MinSalary    int            `json:"min_salary"`
	MaxSalary    int            `json:"max_salary"`
	JobType      models.JobType `json:"job_type"`
}

type UpdateJobRequest struct {
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	Requirements string         `json:"requirements"`
	City         string         `json:"city"`
	MinSalary    int            `json:"min_salary"`
	MaxSalary    int            `json:"max_salary"`
	JobType      models.JobType `json:"job_type"`
}

type UpdateApplicationStatusRequest struct {
	Status models.ApplicationStatus `json:"status" binding:"required"`
}

func (h *CompanyHandler) CreateJob(c *gin.Context) {
	userID := GetUserIDFromContext(c)
	if userID == 0 {
		utils.Unauthorized(c, "unauthorized")
		return
	}

	var req CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	job := &models.Job{
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		City:         req.City,
		MinSalary:    req.MinSalary,
		MaxSalary:    req.MaxSalary,
		JobType:      req.JobType,
	}

	if job.JobType == "" {
		job.JobType = models.JobTypeFullTime
	}

	createdJob, err := h.companyService.CreateJob(userID, job)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, createdJob)
}

func (h *CompanyHandler) UpdateJob(c *gin.Context) {
	userID := GetUserIDFromContext(c)
	if userID == 0 {
		utils.Unauthorized(c, "unauthorized")
		return
	}

	jobID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "invalid job id")
		return
	}

	var req UpdateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	updates := &models.Job{
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		City:         req.City,
		MinSalary:    req.MinSalary,
		MaxSalary:    req.MaxSalary,
		JobType:      req.JobType,
	}

	updatedJob, err := h.companyService.UpdateJob(userID, uint(jobID), updates)
	if err != nil {
		if err.Error() == "unauthorized: job does not belong to your company" {
			utils.Forbidden(c, err.Error())
			return
		}
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, updatedJob)
}

func (h *CompanyHandler) DeactivateJob(c *gin.Context) {
	userID := GetUserIDFromContext(c)
	if userID == 0 {
		utils.Unauthorized(c, "unauthorized")
		return
	}

	jobID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "invalid job id")
		return
	}

	if err := h.companyService.DeactivateJob(userID, uint(jobID)); err != nil {
		if err.Error() == "unauthorized: job does not belong to your company" {
			utils.Forbidden(c, err.Error())
			return
		}
		utils.InternalError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "job deactivated successfully", nil)
}

func (h *CompanyHandler) GetApplicationsByJobID(c *gin.Context) {
	userID := GetUserIDFromContext(c)
	if userID == 0 {
		utils.Unauthorized(c, "unauthorized")
		return
	}

	jobID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "invalid job id")
		return
	}

	applications, err := h.companyService.GetApplicationsByJobID(userID, uint(jobID))
	if err != nil {
		if err.Error() == "unauthorized: job does not belong to your company" {
			utils.Forbidden(c, err.Error())
			return
		}
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, applications)
}

func (h *CompanyHandler) UpdateApplicationStatus(c *gin.Context) {
	userID := GetUserIDFromContext(c)
	if userID == 0 {
		utils.Unauthorized(c, "unauthorized")
		return
	}

	applicationID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "invalid application id")
		return
	}

	var req UpdateApplicationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	application, err := h.companyService.UpdateApplicationStatus(
		userID,
		uint(applicationID),
		req.Status,
	)
	if err != nil {
		if err.Error() == "unauthorized: application does not belong to your company" {
			utils.Forbidden(c, err.Error())
			return
		}
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, application)
}
