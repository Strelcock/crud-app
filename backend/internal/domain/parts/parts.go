package parts

type Part struct {
	ID    string
	Name  string
	Image string
}

func New(id, name, image string) *Part {
	return &Part{id, name, image}
}
