package company

type User struct {
	Name string
	Age  int
}

func NewUser(name string, age int) *User {
	return &User{
		Name: name,
		Age:  age,
	}
}
func (u *User) RegisterUser(name string, age int) map[string]int {
	m := make(map[string]int)
	if v, ok := m[name]; !ok {
		m[name] = v
	}
	return m
}
