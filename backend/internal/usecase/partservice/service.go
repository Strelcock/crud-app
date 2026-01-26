package partservice

import (
	"autocrud/internal/domain/parts"
	"database/sql"
	"errors"
	"log"
)

type PartService struct {
	parts.Repo
}

func New(repo parts.Repo) *PartService {
	return &PartService{repo}
}

func (s *PartService) Create(part *parts.Part) error {
	_, err := s.GetPartById(part.ID, part.User)

	if !errors.Is(err, sql.ErrNoRows) {
		return errors.New("part already exists")
	}

	err = s.Repo.Create(part)
	if err != nil {
		return err
	}
	return nil
}

func (s *PartService) GetAll(userID int64) []parts.Part {
	partsList := s.Repo.GetAll(userID)
	return partsList
}

func (s *PartService) FindById(id string, userID int64) (*parts.Part, error) {
	foundPart, err := s.GetPartById(id, userID)
	if err != nil {
		return nil, err
	}
	log.Println("service: ", foundPart)
	return foundPart, nil
}

func (s *PartService) Delete(id string) error {
	err := s.Repo.Delete(id)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("delete: part not exists")
	}
	return err
}
