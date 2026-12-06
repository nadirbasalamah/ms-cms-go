package features

import (
	"context"

	"common/db/models"
	"common/dtos"

	"gorm.io/gorm"
)

type Service interface {
	Create(ctx context.Context, req *dtos.CreateContentRequest) (models.Content, error)
	List(ctx context.Context) ([]models.Content, error)
	Get(ctx context.Context, id uint) (models.Content, error)
	Update(ctx context.Context, id uint, req *dtos.UpdateContentRequest) (models.Content, error)
	Delete(ctx context.Context, id uint) error
}

type service struct {
	repository *gorm.DB
}

var _ Service = (*service)(nil)

func New(repository *gorm.DB) Service {
	return &service{repository: repository}
}

func (s *service) Create(ctx context.Context, req *dtos.CreateContentRequest) (models.Content, error) {
	content := models.Content{
		Title:   req.Title,
		Content: req.Content,
	}
	if err := s.repository.WithContext(ctx).Create(&content).Error; err != nil {
		return models.Content{}, err
	}
	return content, nil
}

func (s *service) List(ctx context.Context) ([]models.Content, error) {
	var contents []models.Content
	if err := s.repository.WithContext(ctx).Order("id ASC").Find(&contents).Error; err != nil {
		return nil, err
	}
	return contents, nil
}

func (s *service) Get(ctx context.Context, id uint) (models.Content, error) {
	var content models.Content
	if err := s.repository.WithContext(ctx).First(&content, id).Error; err != nil {
		return models.Content{}, err
	}
	return content, nil
}

func (s *service) Update(ctx context.Context, id uint, req *dtos.UpdateContentRequest) (models.Content, error) {
	repository := s.repository.WithContext(ctx)
	result := repository.Model(&models.Content{}).Where("id = ?", id).Updates(map[string]any{
		"title":   req.Title,
		"content": req.Content,
	})
	if result.Error != nil {
		return models.Content{}, result.Error
	}
	if result.RowsAffected == 0 {
		return models.Content{}, gorm.ErrRecordNotFound
	}

	var content models.Content
	if err := repository.First(&content, id).Error; err != nil {
		return models.Content{}, err
	}
	return content, nil
}

func (s *service) Delete(ctx context.Context, id uint) error {
	result := s.repository.WithContext(ctx).Delete(&models.Content{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
