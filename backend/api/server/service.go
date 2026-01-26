package server

import "autocrud/internal/domain/parts"

type IPartsService interface {
	Create(part *parts.Part) error
	FindById(id string, userID int64) (*parts.Part, error)
	GetAll(userID int64) []parts.Part
	Delete(id string) error
	Update(part *parts.Part) error
}
