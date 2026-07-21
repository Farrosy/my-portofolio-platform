package dto

type SuccessResponseProjects struct {
	Success bool              `json:"success" example:"true"`
	Message string            `json:"message" example:"berhasil mengambil data project"`
	Data    []ProjectResponse `json:"data"`
}

type SuccessResponseProject struct {
	Success bool            `json:"success" example:"true"`
	Message string          `json:"message" example:"project berhasil dibuat"`
	Data    ProjectResponse `json:"data"`
}

type SuccessResponseLogin struct {
	Success bool          `json:"success" example:"true"`
	Message string        `json:"message" example:"login berhasil"`
	Data    LoginResponse `json:"data"`
}

type SuccessResponseContact struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"pesan berhasil dikirim"`
	Data    any    `json:"data"`
}

type ErrorResponseValidation struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"title wajib diisi"`
}

type ErrorResponseUnauthorized struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"token tidak ditemukan"`
}

type ErrorResponseNotFound struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"project tidak ditemukan"`
}
