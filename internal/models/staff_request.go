package models

type StaffCreateInput struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	HospitalID int    `json:"hospital_id"`
}

type StaffLoginInput struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	HospitalID int    `json:"hospital_id"`
}
