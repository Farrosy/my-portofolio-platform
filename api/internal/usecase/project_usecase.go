package usecase

import (
	"github.com/Farrosy/portfolio-platform/api/internal/domain"
	"github.com/Farrosy/portfolio-platform/api/internal/dto"
)

type ProjectUsecase struct {
	repo domain.ProjectRepository
}

func NewProjectUsecase(repo domain.ProjectRepository) *ProjectUsecase {
	return &ProjectUsecase{repo: repo}
}

func (u *ProjectUsecase) Create(req dto.CreateProjectRequest) (*dto.ProjectResponse, error) {
	project := &domain.Project{
		Title:        req.Title,
		Description:  req.Description,
		TechStack:    req.TechStack,
		ThumbnailURL: req.ThumbnailURL,
		DemoURL:      req.DemoURL,
		RepoURL:      req.RepoURL,
		IsFeatured:   req.IsFeatured,
		DisplayOrder: req.DisplayOrder,
	}

	if err := u.repo.Create(project); err != nil {
		return nil, err
	}

	return toProjectResponse(project), nil
}

func (u *ProjectUsecase) GetAll() ([]dto.ProjectResponse, error) {
	projects, err := u.repo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ProjectResponse, 0, len(projects))
	for _, p := range projects {
		responses = append(responses, *toProjectResponse(&p))
	}

	return responses, nil
}

func (u *ProjectUsecase) GetByID(id uint) (*dto.ProjectResponse, error) {
	project, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return toProjectResponse(project), nil
}

func (u *ProjectUsecase) Update(id uint, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error) {
	project, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	project.Title = req.Title
	project.Description = req.Description
	project.TechStack = req.TechStack
	project.ThumbnailURL = req.ThumbnailURL
	project.DemoURL = req.DemoURL
	project.RepoURL = req.RepoURL
	project.IsFeatured = req.IsFeatured
	project.DisplayOrder = req.DisplayOrder

	if err := u.repo.Update(project); err != nil {
		return nil, err
	}

	return toProjectResponse(project), nil
}

func (u *ProjectUsecase) Delete(id uint) error {
	_, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}
	return u.repo.Delete(id)
}

func toProjectResponse(p *domain.Project) *dto.ProjectResponse {
	return &dto.ProjectResponse{
		ID:           p.ID,
		Title:        p.Title,
		Description:  p.Description,
		TechStack:    p.TechStack,
		ThumbnailURL: p.ThumbnailURL,
		DemoURL:      p.DemoURL,
		RepoURL:      p.RepoURL,
		IsFeatured:   p.IsFeatured,
		DisplayOrder: p.DisplayOrder,
	}
}
