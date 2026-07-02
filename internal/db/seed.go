package db

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedDefaults(ctx context.Context, conn *gorm.DB) error {
	return conn.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureUser(tx, "admin@footballscore.com", "admin123", "admin"); err != nil {
			return err
		}
		if err := ensureUser(tx, "user@footballscore.com", "user123", "user"); err != nil {
			return err
		}
		return nil
	})
}

func ensureUser(tx *gorm.DB, email, password, role string) error {
	var exists bool
	if err := tx.Raw("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)", email).Scan(&exists).Error; err != nil {
		return fmt.Errorf("check user %s: %w", email, err)
	}
	if exists {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password for %s: %w", email, err)
	}

	if err := tx.Exec(
		"INSERT INTO users (email, password_hash, role) VALUES (?, ?, ?)",
		email, string(hash), role,
	).Error; err != nil {
		return fmt.Errorf("insert user %s: %w", email, err)
	}
	return nil
}
