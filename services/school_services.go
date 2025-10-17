package service

import (
	"axel/database"
	"axel/models"
	"database/sql"
)

type SchoolService struct {
	DB *sql.DB
}

func NewSchoolService() *SchoolService {
	return &SchoolService{DB: database.DB}

}

func (s *SchoolService) CreateSchool(school *models.School) error {
	query := `INSERT INTO schools (	name, subdomain, email, phone, address, test_link, is_active) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id;`
	err := s.DB.QueryRow(query, school.Name, school.Subdomain, school.Email, school.Phone, school.Address, school.TestLink, school.IsActive).Scan()

	return err

}
