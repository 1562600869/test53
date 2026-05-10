package handlers

import (
	"job-portal/services"
	"job-portal/utils"

	"github.com/gin-gonic/gin"
)

type JobHandler struct {
	jobService services.JobService
}

func NewJobHandler(jobService services.JobService) *JobHandler {
	return &JobHandler{jobService: jobService}
}

func (h *JobHandler) GetHotJobs(c *gin.Context) {
	jobs, err := h.jobService.GetHotJobs()
	if err != nil {
		utils.InternalError(c, err.Error())
		return
	}

	utils.Success(c, jobs)
}
