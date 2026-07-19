package dto

type CreateProjectRequest struct {
	Title        string `json:"title" binding:"required,min=3,max=150"`
	Description  string `json:"description" binding:"max=2000"`
	TechStack    string `json:"tech_stack" binding:"max=255"`
	ThumbnailURL string `json:"thumbnail_url"`
	DemoURL      string `json:"demo_url"`
	RepoURL      string `json:"repo_url"`
	IsFeatured   bool   `json:"is_featured"`
	DisplayOrder int    `json:"display_order"`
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
	ID           uint   `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	TechStack    string `json:"tech_stack"`
	ThumbnailURL string `json:"thumbnail_url"`
	DemoURL      string `json:"demo_url"`
	RepoURL      string `json:"repo_url"`
	IsFeatured   bool   `json:"is_featured"`
	DisplayOrder int    `json:"display_order"`
}
