package parts

type Repo interface {
	GetPartById(id string, user int64) (*Part, error)
	GetAll(user int64) []Part
	Create(part *Part) error
	Delete(id string) error
	Update(part *Part) error
}
