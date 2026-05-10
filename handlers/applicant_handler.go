package handlers

import (
	"strconv"

	"job-portal/services"
	"job-portal/utils"

	"github.com/gin-gonic/gin"
)

type ApplicantHandler struct {
	applicantService services.ApplicantService
}

func NewApplicantHandler(applicantService services.ApplicantService) *ApplicantHandler {
	return &ApplicantHandler{applicantService: applicantService}
}

type ApplyJobRequest struct {
	ResumeText string `json:"resume_text"`
}

type SearchJobsQuery struct {
	Keyword   string `form:"keyword"`
	City      string `form:"city"`
	JobType   string `form:"job_type"`
	MinSalary int    `form:"min_salary"`
	MaxSalary int    `form:"max_salary"`
}

func (h *ApplicantHandler) SearchJobs(c *gin.Context) {
	userID := GetUserIDFromContext(c)
	if userID == 0 {
		utils.Unauthorized(c, "unauthorized")
		return
	}

	var query SearchJobsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	jobs, err := h.applicantService.SearchJobs(
		query.Keyword,
		query.City,
		query.JobType,
		query.MinSalary,
		query.MaxSalary,
	)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, jobs)
}

func (h *ApplicantHandler) AddFavorite(c *gin.Context) {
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

	if err := h.applicantService.AddFavorite(userID, uint(jobID)); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "job added to favorites successfully", nil)
}

func (h *ApplicantHandler) RemoveFavorite(c *gin.Context) {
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

	if err := h.applicantService.RemoveFavorite(userID, uint(jobID)); err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "job removed from favorites successfully", nil)
}

func (h *ApplicantHandler) GetFavorites(c *gin.Context) {
	userID := GetUserIDFromContext(c)
	if userID == 0 {
		utils.Unauthorized(c, "unauthorized")
		return
	}

	favorites, err := h.applicantService.GetFavorites(userID)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, favorites)
}

func (h *ApplicantHandler) ApplyForJob(c *gin.Context) {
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

	var req ApplyJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	application, err := h.applicantService.ApplyForJob(
		userID,
		uint(jobID),
		req.ResumeText,
	)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, application)
}

func (h *ApplicantHandler) GetMyApplications(c *gin.Context) {
	userID := GetUserIDFromContext(c)
	if userID == 0 {
		utils.Unauthorized(c, "unauthorized")
		return
	}

	applications, err := h.applicantService.GetMyApplications(userID)
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, applications)
}
