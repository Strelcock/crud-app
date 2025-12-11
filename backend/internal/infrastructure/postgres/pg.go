package postgres

import (
	"autocrud/internal/domain/parts"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Database struct {
	*sqlx.DB
}

const driver = "postgres"

func New(dsn string) *Database {

	for i := range 5 {
		time.Sleep(time.Second * time.Duration(i))
		db, err := sqlx.Connect(driver, dsn)
		if err == nil {
			log.Println("Service connected to db successfully")
			return &Database{db}
		}
		log.Println("cant connect to db: ", err)
	}

	return nil
}

func (db *Database) Create(part *parts.Part) error {
	model := PartToModel(*part)
	_, err := db.DB.NamedExec("INSERT INTO parts (id, name, image) VALUES (:id, :name, :image)", model)
	if err != nil {
		return err
	}
	return nil
}

func (db *Database) GetPartById(id string) (*parts.Part, error) {
	var res model

	err := db.DB.Get(&res, "SELECT * FROM parts WHERE TRIM(id) = $1", id)
	if err != nil {

		return nil, err
	}
	log.Println("repo: ", res)

	return res.ToPart(), nil
}

func (db *Database) GetAll() []parts.Part {
	var models []model
	err := db.DB.Select(&models, "SELECT * FROM parts")
	if err != nil {
		log.Println("GetAll error:", err)
		return nil
	}
	var partsList []parts.Part
	for _, m := range models {
		partsList = append(partsList, *m.ToPart())
	}
	return partsList
}

func (db *Database) Delete(id string) error {
	_, err := db.DB.Exec("DELETE FROM parts WHERE id = $1", id)
	if err != nil {
		return err
	}
	return nil
}

func (db *Database) Update(part *parts.Part) error {
	model := PartToModel(*part)
	_, err := db.DB.Exec("UPDATE parts SET name = $1, image = $2 WHERE id = $3", model.Name, model.Image, model.Id)
	return err
}
