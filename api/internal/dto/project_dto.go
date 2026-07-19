package dto

type CreateProjectRequest struct {
	Title        string `json:"title" binding:"required,min=3,max=150" example:"Portfolio Website"`
	Description  string `json:"description" binding:"max=2000" example:"Website portfolio pribadi dibangun dengan Go, Gin, dan GORM"`
	TechStack    string `json:"tech_stack" binding:"max=255" example:"Go, Gin, GORM, MySQL, Redis"`
	ThumbnailURL string `json:"thumbnail_url" example:"https://example.com/thumbnail.jpg"`
	DemoURL      string `json:"demo_url" example:"https://myportfolio.com"`
	RepoURL      string `json:"repo_url" example:"https://github.com/USERNAME/portfolio-platform"`
	IsFeatured   bool   `json:"is_featured" example:"true"`
	DisplayOrder int    `json:"display_order" example:"1"`
}

type UpdateProjectRequest struct {
	Title        string `json:"title" binding:"required,min=3,max=150"`
	Description  string `json:"description" binding:"max=2000"`
	TechStack    string `json:"tech_stack" binding:"max=255"`
	ThumbnailURL string `json:"thumbnail_url"`
	DemoURL      string `json:"demo_url"`
	RepoURL      string `json:"repo_url"`
	IsFeatured   bool   `json:"is_featured"`
	DisplayOrder int    `json:"display_order"`
}

type ProjectResponse struct {
	ID           uint   `json:"id" example:"1"`
	Title        string `json:"title" example:"Portfolio Website"`
	Description  string `json:"description" example:"Website portfolio pribadi dibangun dengan Go, Gin, dan GORM"`
	TechStack    string `json:"tech_stack" example:"Go, Gin, GORM, MySQL, Redis"`
	ThumbnailURL string `json:"thumbnail_url" example:"https://example.com/thumbnail.jpg"`
	DemoURL      string `json:"demo_url" example:"https://myportfolio.com"`
	RepoURL      string `json:"repo_url" example:"https://github.com/USERNAME/portfolio-platform"`
	IsFeatured   bool   `json:"is_featured" example:"true"`
	DisplayOrder int    `json:"display_order" example:"1"`
}
