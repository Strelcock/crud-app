package parts

type Part struct {
	ID    string
	Name  string
	Image string
	User  int64
}

func New(id, name, image string, user int64) *Part {
	return &Part{id, name, image,  user}
}
