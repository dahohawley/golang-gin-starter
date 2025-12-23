package repositories

import (
	"sales/config"
	"sales/models"
)

type SampleRepository struct {
	DB config.Database
}

type FindManyOptions struct {
	limit       int
	page        int
	searchValue string
}

func NewSampleRepository(db config.Database) *SampleRepository {
	return &SampleRepository{
		DB: db,
	}
}

func (r *SampleRepository) FindMany(opt *FindManyOptions) ([]models.Sample, error) {
	var samples []models.Sample

	limit := int(10)
	page := int(1)

	if opt != nil {
		if opt.limit > 0 {
			limit = opt.limit
		}

		if opt.page > 0 {
			page = opt.page
		}
	}
	offset := (page - 1) * limit
	query := r.DB.Postgres.Limit(limit).Offset(offset)

	if opt != nil && opt.searchValue != "" {
		query = query.Where("name like ?", "%"+opt.searchValue+"%")
	}

	err := query.Find(&samples).Error
	return samples, err

}

func (r *SampleRepository) Create(sample *models.Sample) error {
	err := r.DB.Postgres.Create(sample).Error
	return err
}
