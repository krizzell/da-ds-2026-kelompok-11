package domain

import "strings"

const (
	RolePusatHKBP = "PUSAT_HKBP"
	RoleHuria     = "HURIA"
)

// NormalizeRole accepts legacy values only as an explicit compatibility mapping.
// An unrecognized value has no permissions.
func NormalizeRole(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "PUSAT_HKBP", "PUSAT HKBP", "SUPERADMIN", "SUPER_ADMIN":
		return RolePusatHKBP
	case "HURIA", "ADMIN":
		return RoleHuria
	default:
		return ""
	}
}
