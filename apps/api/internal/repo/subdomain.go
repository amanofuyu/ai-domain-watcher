package repo

import (
	"database/sql"

	"github.com/domain-watcher/api/internal/model"
)

type SubdomainRepo struct {
	db *sql.DB
}

func NewSubdomainRepo(db *sql.DB) *SubdomainRepo {
	return &SubdomainRepo{db: db}
}

func (r *SubdomainRepo) ListByDomainID(domainID int) ([]model.Subdomain, error) {
	rows, err := r.db.Query(
		"SELECT id, prefix, record_type, value, domain_id FROM subdomains WHERE domain_id = ? ORDER BY id",
		domainID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []model.Subdomain
	for rows.Next() {
		var s model.Subdomain
		if err := rows.Scan(&s.ID, &s.Prefix, &s.RecordType, &s.Value, &s.DomainID); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

func (r *SubdomainRepo) Exists(id int) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM subdomains WHERE id = ?)", id).Scan(&exists)
	return exists, err
}
