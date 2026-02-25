package repo

import (
	"database/sql"

	"github.com/domain-watcher/api/internal/model"
)

type DomainRepo struct {
	db *sql.DB
}

func NewDomainRepo(db *sql.DB) *DomainRepo {
	return &DomainRepo{db: db}
}

func (r *DomainRepo) List() ([]model.RootDomain, error) {
	rows, err := r.db.Query("SELECT id, domain_name, registrar FROM root_domains ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []model.RootDomain
	for rows.Next() {
		var d model.RootDomain
		if err := rows.Scan(&d.ID, &d.DomainName, &d.Registrar); err != nil {
			return nil, err
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

func (r *DomainRepo) Exists(id int) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM root_domains WHERE id = ?)", id).Scan(&exists)
	return exists, err
}
