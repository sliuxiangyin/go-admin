package services

type AdminService struct {
}

func NewAdminService() *AdminService {
	return &AdminService{}
}

func (ctr *AdminService) Index() error {
	return nil
}
func (ctr *AdminService) Get() error {
	return nil
}
func (ctr *AdminService) Save() error {
	return nil
}
func (ctr *AdminService) Delete() error {
	return nil
}
func (ctr *AdminService) Page() error {
	return nil
}
func (ctr *AdminService) BatchDelete() error {
	return nil
}
