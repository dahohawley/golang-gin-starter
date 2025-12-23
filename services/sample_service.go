package services

import (
	"sales/models"
	"sales/repositories"
)

type SampleService struct {
	Repo *repositories.SampleRepository
}

func NewSampleService(repo *repositories.SampleRepository) *SampleService{
	return &SampleService{
		Repo: repo,
	}
}

func (s *SampleService) FindMany(opt *repositories.FindManyOptions) ([]models.Sample, error){
	return s.Repo.FindMany(opt)
}

func (s *SampleService) Create(sample *models.Sample) (*models.Sample, error){
	if err := s.Repo.Create(sample); err != nil {
		return nil, err
	}

	return sample , nil
}
