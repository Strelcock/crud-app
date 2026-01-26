package postgres

import "autocrud/internal/domain/parts"

type model struct {
	Id     string `db:"id"`
	Name   string `db:"name"`
	Image  string `db:"image"`
	UserID int64  `db:"user_id"` // <- изменил User на UserID и тег на user_id
}

func PartToModel(part parts.Part) *model {
	return &model{
		Id:     part.ID,
		Name:   part.Name,
		Image:  part.Image,
		UserID: part.User,
	}
}

func (m *model) ToPart() *parts.Part {
	return &parts.Part{
		ID:    m.Id,
		Name:  m.Name,
		Image: m.Image,
		User:  m.UserID,
	}
}
