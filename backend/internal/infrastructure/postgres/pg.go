package postgres

import (
	"autocrud/internal/domain/parts"
	"database/sql"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type PartsDB struct {
	*sqlx.DB
}

type UserDB struct {
	*sqlx.DB
}

type Database struct {
	*PartsDB
	*UserDB
}

const driver = "postgres"

func New(dsn string) *Database {
	for i := range 5 {
		time.Sleep(time.Second * time.Duration(i))
		db, err := sqlx.Connect(driver, dsn)
		if err == nil {
			log.Println("Service connected to db successfully")
			return &Database{
				PartsDB: &PartsDB{db},
				UserDB:  &UserDB{db},
			}
		}
		log.Println("cant connect to db: ", err)
	}

	return nil
}

func (db *PartsDB) Create(part *parts.Part) error {
	model := PartToModel(*part)
	_, err := db.DB.NamedExec("INSERT INTO parts (id, name, image, user_id) VALUES (:id, :name, :image, :user_id)", model)
	if err != nil {
		return err
	}
	return nil
}

func (db *PartsDB) GetPartById(id string, userID int64) (*parts.Part, error) {
	var res model

	err := db.DB.Get(&res, "SELECT * FROM parts WHERE TRIM(id) = $1 AND user_id = $2", id, userID)
	if err != nil {
		return nil, err
	}
	log.Println("repo: ", res)

	return res.ToPart(), nil
}

func (db *PartsDB) GetAll(userID int64) []parts.Part {
	var models []model
	err := db.DB.Select(&models, "SELECT * FROM parts WHERE user_id = $1", userID)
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

func (db *PartsDB) Delete(id string) error {
	result, err := db.DB.Exec("DELETE FROM parts WHERE id = $1", id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (db *PartsDB) Update(part *parts.Part) error {
	model := PartToModel(*part)
	result, err := db.DB.Exec("UPDATE parts SET name = $1, image = $2 WHERE id = $3 AND user_id = $4",
		model.Name, model.Image, model.Id, model.UserID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}
