package postgres

import "autocrud/internal/domain/parts"

type model struct {
	Id    string `db:"id"`
	Name  string `db:"name"`
	Image string `db:"image"`
}

func PartToModel(part parts.Part) *model {
	return &model{part.ID, part.Name, part.Image}
}

func (m *model) ToPart() *parts.Part {
	return &parts.Part{ID: m.Id, Name: m.Name, Image: m.Image}
}
