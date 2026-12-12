package domain

import "testing"

func TestNormalizeRole(t *testing.T) {
	cases := map[string]string{
		"SuperAdmin": RolePusatHKBP, "SUPER_ADMIN": RolePusatHKBP,
		"PUSAT_HKBP": RolePusatHKBP, "Pusat HKBP": RolePusatHKBP,
		"Admin": RoleHuria, "HURIA": RoleHuria, "Huria": RoleHuria,
		"": "", "unknown": "", "admin_distrik": "",
	}
	for input, want := range cases {
		if got := NormalizeRole(input); got != want {
			t.Errorf("NormalizeRole(%q)=%q, want %q", input, got, want)
		}
	}
}
