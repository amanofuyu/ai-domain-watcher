package database

import (
	"database/sql"
	"fmt"
	"log"
)

func Seed(db *sql.DB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM root_domains").Scan(&count); err != nil {
		return fmt.Errorf("check root_domains: %w", err)
	}
	if count > 0 {
		log.Println("seed: data already exists, skipping")
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec("INSERT INTO root_domains (domain_name, registrar) VALUES (?, ?)", "example.com", "GoDaddy")
	if err != nil {
		return fmt.Errorf("insert root_domain: %w", err)
	}
	domainID, _ := res.LastInsertId()

	subdomains := []struct {
		prefix, recordType, value string
	}{
		{"www", "A", "192.0.2.1"},
		{"api", "CNAME", "api.example.com"},
		{"mail", "MX", "mail.example.com"},
		{"drive", "CNAME", "drive.example.com"},
		{"calendar", "CNAME", "calendar.example.com"},
	}

	for _, s := range subdomains {
		if _, err := tx.Exec(
			"INSERT INTO subdomains (prefix, record_type, value, domain_id) VALUES (?, ?, ?, ?)",
			s.prefix, s.recordType, s.value, domainID,
		); err != nil {
			return fmt.Errorf("insert subdomain %s: %w", s.prefix, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed: %w", err)
	}

	log.Println("seed: inserted example.com with 5 subdomains")
	return nil
}
