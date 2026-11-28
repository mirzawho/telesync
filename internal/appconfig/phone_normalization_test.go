package appconfig_test

import (
	"testing"

	"github.com/mirza/telesync/internal/appconfig"
)

func TestNormalizePhoneConvertsPersianDigits(t *testing.T) {
	got := appconfig.NormalizePhone("+۹۸ (۹۱۲) ۱۲۳-۴۵۶۷")
	const want = "+989121234567"
	if got != want {
		t.Fatalf("NormalizePhone() = %q, want %q", got, want)
	}
}
