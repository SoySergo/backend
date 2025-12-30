package userDomain

type Owner struct {
	ID          *int   `json:"id,omitempty"`
	Name        string `json:"name" validate:"required"`
	IsOwner     bool   `json:"is_owner"`
	CompanyName string `json:"company_name,omitempty"`
	Phone       string `json:"phone,omitempty"`
}

type OwnerEstateCreate struct {
	EstateID uint64
	Owner
}

type OwnerShortInfo struct {
	ID          *int   `json:"id,omitempty"`
	Name        string `json:"name" validate:"required"`
	IsOwner     bool   `json:"is_owner"`
	CompanyName string `json:"company_name,omitempty"`
}
