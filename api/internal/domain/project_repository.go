package domain

type ProjectRepository interface {
	Create(project *Project) error
	FindAll() ([]Project, error)
	FindByID(id uint) (*Project, error)
	Update(project *Project) error
	Delete(id uint) error
}
