package mysql

import (
	"gorm.io/gorm"

	"github.com/Farrosy/portfolio-platform/api/internal/domain"
)

type ProjectRepositoryMySQL struct {
	db *gorm.DB
}

func NewProjectRepositoryMySQL(db *gorm.DB) *ProjectRepositoryMySQL {
	return &ProjectRepositoryMySQL{db: db}
}

func (r *ProjectRepositoryMySQL) Create(project *domain.Project) error {
	return r.db.Create(project).Error
}

func (r *ProjectRepositoryMySQL) FindAll() ([]domain.Project, error) {
	var projects []domain.Project
	err := r.db.Order("display_order asc").Find(&projects).Error
	return projects, err
}

func (r *ProjectRepositoryMySQL) FindByID(id uint) (*domain.Project, error) {
	var project domain.Project
	err := r.db.First(&project, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepositoryMySQL) Update(project *domain.Project) error {
	return r.db.Save(project).Error
}

func (r *ProjectRepositoryMySQL) Delete(id uint) error {
	return r.db.Delete(&domain.Project{}, id).Error
}
