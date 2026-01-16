package pgxutils

import (
	"s2e2-s3e1/go-students-tgminiapp-frontend/internal/domain"

	"github.com/jackc/pgx/v5"
)

func UserArgs(user *domain.User) pgx.NamedArgs {
	return pgx.NamedArgs{
		"username":      user.Username,
		"password_hash": user.PasswordHash,
		"email":         user.Email,
		"phone_number":  user.PhoneNumber,
		"group_id":      user.GroupID,
		"role":          user.Role,
	}
}
