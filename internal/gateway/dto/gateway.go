package dto

type ReportDTO struct {
	ID            string `json:"id"`
	WorkID        string `json:"work_id"`
	IsPlagiarized bool   `json:"is_plagiarized"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

type GatewayResponseDTO struct {
	Report ReportDTO `json:"report"`
}

type GatewayReportsResponseDTO struct {
	Reports []ReportDTO `json:"reports"`
}
