package repository

import (
	"context"

	"github.com/atozpw/go-billing-mobile-api/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByID(ctx context.Context, karID string) (models.User, error) {
	const query = `
		SELECT a.kar_id, a.kar_nama, a.kar_pass, b.kp_ket, a.device_id
		FROM tm_karyawan a
		JOIN tr_kota_pelayanan b ON a.kp_kode = b.kp_kode
		WHERE a.kar_id = ? AND a.grup_id = '020'
	`
	var user models.User
	err := r.db.WithContext(ctx).Raw(query, karID).Scan(&user).Error
	return user, err
}

func (r *UserRepository) VerifyDeviceCode(ctx context.Context, karID, code string) (bool, error) {
	const query = `
		SELECT kar_id
		FROM tm_karyawan
		WHERE kar_id = ? AND grup_id = '020' AND device_id = ?
	`
	var row struct {
		KarId string
	}
	if err := r.db.WithContext(ctx).Raw(query, karID, code).Scan(&row).Error; err != nil {
		return false, err
	}
	return row.KarId != "", nil
}

func (r *UserRepository) UpdateDeviceID(ctx context.Context, karID, deviceID string) error {
	const query = `
		UPDATE tm_karyawan
		SET device_id = ?
		WHERE kar_id = ? AND grup_id = '020'
	`
	return r.db.WithContext(ctx).Exec(query, deviceID, karID).Error
}

func (r *UserRepository) UpdatePassword(ctx context.Context, karID, hashedPassword string) error {
	const query = `
		UPDATE tm_karyawan
		SET kar_pass = ?
		WHERE kar_id = ? AND grup_id = '020'
	`
	return r.db.WithContext(ctx).Exec(query, hashedPassword, karID).Error
}
