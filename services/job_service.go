package services

import (
	"encoding/json"
	"time"

	"job-portal/config"
	"job-portal/models"
	"job-portal/repositories"
	"job-portal/utils"

	"github.com/go-redis/redis/v8"
)

type JobService interface {
	GetHotJobs() ([]models.Job, error)
}

type jobService struct {
	jobRepo repositories.JobRepository
	redis   *redis.Client
}

func NewJobService(jobRepo repositories.JobRepository, redis *redis.Client) JobService {
	return &jobService{
		jobRepo: jobRepo,
		redis:   redis,
	}
}

func (s *jobService) GetHotJobs() ([]models.Job, error) {
	ctx := utils.GetContext()
	cacheKey := "hot_jobs"

	cachedData, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var jobs []models.Job
		if err := json.Unmarshal([]byte(cachedData), &jobs); err == nil {
			return jobs, nil
		}
	}

	jobs, err := s.jobRepo.GetHotJobs()
	if err != nil {
		return nil, err
	}

	jobsJSON, err := json.Marshal(jobs)
	if err == nil {
		ttl := time.Duration(config.GlobalConfig.App.CacheTTLSeconds) * time.Second
		s.redis.Set(ctx, cacheKey, jobsJSON, ttl)
	}

	return jobs, nil
}
