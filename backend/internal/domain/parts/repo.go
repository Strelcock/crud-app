package parts

type Repo interface {
	GetPartById(id string) (*Part, error)
	GetAll() []Part
	Create(part *Part) error
	Delete(id string) error
	Update(part *Part) error
}
