package server

import "autocrud/internal/domain/parts"

type IPartsService interface {
	Create(part *parts.Part) error
	FindById(id string) (*parts.Part, error)
	GetAll() []parts.Part
	Delete(id string) error
	Update(part *parts.Part) error
}
