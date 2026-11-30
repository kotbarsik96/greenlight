package data

import (
	"database/sql"
	"errors"
)

var (
	ErrDbRecordNotFound = errors.New("запись не найдена")
	ErrEditConflict     = errors.New("конфликт при редактировании")
)

type Models struct {
	Movies      MovieModel
	Users       UserModel
	Permissions PermissionModel
	Tokens      TokenModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Movies:      MovieModel{DB: db},
		Users:       UserModel{DB: db},
		Permissions: PermissionModel{DB: db},
		Tokens:      TokenModel{DB: db},
	}
}
