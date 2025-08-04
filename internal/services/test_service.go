package services

type TestService struct {
}

func NewTestService() *TestService {
	return &TestService{}
}

func (ctr *TestService) Index() error {
	return nil
}
func (ctr *TestService) Get() error {
	return nil
}
func (ctr *TestService) Save() error {
	return nil
}
func (ctr *TestService) Delete() error {
	return nil
}
func (ctr *TestService) Page() error {
	return nil
}
func (ctr *TestService) BatchDelete() error {
	return nil
}
