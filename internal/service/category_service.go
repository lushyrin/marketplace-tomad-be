package service

import (
	"errors"
	"tomad/internal/dto"
	models "tomad/internal/model"
	"tomad/internal/repository"
)

type CategoryService interface {
	Create(req dto.CreateCategoryRequest) (*models.Category, error)
	GetByID(id string) (*models.Category, error)
	GetBySlug(slug string) (*models.Category, error)
	ListRoots() ([]models.Category, error)
	Update(id string, req dto.UpdateCategoryRequest) (*models.Category, error)
	Delete(id string) error
}

type categoryService struct {
	catRepo repository.CategoryRepository
}

func NewCategoryService(catRepo repository.CategoryRepository) CategoryService {
	return &categoryService{catRepo}
}

func (s *categoryService) Create(req dto.CreateCategoryRequest) (*models.Category, error) {
	if existing, err := s.catRepo.FindBySlug(req.Slug); err == nil && existing != nil {
		return nil, errors.New("slug already taken")
	}

	cat := &models.Category{
		Name: req.Name, Slug: req.Slug, ParentID: req.ParentID,
	}
	if err := s.catRepo.Create(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *categoryService) GetByID(id string) (*models.Category, error) {
	return s.catRepo.FindByID(id)
}

func (s *categoryService) GetBySlug(slug string) (*models.Category, error) {
	return s.catRepo.FindBySlug(slug)
}

func (s *categoryService) ListRoots() ([]models.Category, error) {
	return s.catRepo.ListRoots()
}

func (s *categoryService) Update(id string, req dto.UpdateCategoryRequest) (*models.Category, error) {
	cat, err := s.catRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		cat.Name = req.Name
	}
	if req.Slug != "" {
		cat.Slug = req.Slug
	}
	if req.ParentID != nil {
		cat.ParentID = req.ParentID
	}

	if err := s.catRepo.Update(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *categoryService) Delete(id string) error {
	return s.catRepo.Delete(id)
}
