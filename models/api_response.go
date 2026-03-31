package models

type ApiResponse struct {
	Status string      `json:"Status"`
	ErrMsg string      `json:"ErrMsg"`
	Data   interface{} `json:"Data"`
}
