package params

type AdminUserParam struct {
	Username string
	Password string
	Email    string
	Phone    string
	Avatar   string
	Status   bool
	Roles    []int64
}
