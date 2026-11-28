package telemetry_test

import (
	"testing"

	"github.com/mirza/telesync/internal/telemetry"
)

func TestDeriveWordPressHealthUsesIndependentHTTPRESTAndAuthenticationChecks(t *testing.T) {
	tests := []struct {
		name   string
		checks telemetry.WordPressHealthChecks
		want   telemetry.WordPressOverallHealth
	}{
		{
			name: "healthy authenticated site",
			checks: telemetry.WordPressHealthChecks{
				Website:        telemetry.WordPressCheckHealthy,
				PublicRESTAPI:  telemetry.WordPressCheckHealthy,
				Authentication: telemetry.WordPressCheckHealthy,
				Permissions:    telemetry.WordPressCheckHealthy,
			},
			want: telemetry.WordPressOverallHealthy,
		},
		{
			name: "ICMP failure does not override healthy HTTP checks",
			checks: telemetry.WordPressHealthChecks{
				Website:        telemetry.WordPressCheckHealthy,
				PublicRESTAPI:  telemetry.WordPressCheckHealthy,
				Authentication: telemetry.WordPressCheckHealthy,
				Permissions:    telemetry.WordPressCheckHealthy,
				NetworkProbe:   telemetry.WordPressCheckTimeout,
			},
			want: telemetry.WordPressOverallHealthy,
		},
		{
			name: "invalid credentials remain distinct",
			checks: telemetry.WordPressHealthChecks{
				Website:        telemetry.WordPressCheckHealthy,
				PublicRESTAPI:  telemetry.WordPressCheckHealthy,
				Authentication: telemetry.WordPressCheckInvalidCredentials,
				Permissions:    telemetry.WordPressCheckUnknown,
			},
			want: telemetry.WordPressOverallAuthenticationProblem,
		},
		{
			name: "permission denial remains distinct",
			checks: telemetry.WordPressHealthChecks{
				Website:        telemetry.WordPressCheckHealthy,
				PublicRESTAPI:  telemetry.WordPressCheckHealthy,
				Authentication: telemetry.WordPressCheckHealthy,
				Permissions:    telemetry.WordPressCheckPermissionDenied,
			},
			want: telemetry.WordPressOverallPermissionProblem,
		},
		{
			name: "public REST API failure",
			checks: telemetry.WordPressHealthChecks{
				Website:        telemetry.WordPressCheckHealthy,
				PublicRESTAPI:  telemetry.WordPressCheckUnavailable,
				Authentication: telemetry.WordPressCheckUnknown,
				Permissions:    telemetry.WordPressCheckUnknown,
			},
			want: telemetry.WordPressOverallRESTAPIProblem,
		},
		{
			name: "site unavailable takes precedence over dependent checks",
			checks: telemetry.WordPressHealthChecks{
				Website:        telemetry.WordPressCheckUnavailable,
				PublicRESTAPI:  telemetry.WordPressCheckUnavailable,
				Authentication: telemetry.WordPressCheckUnknown,
				Permissions:    telemetry.WordPressCheckUnknown,
			},
			want: telemetry.WordPressOverallUnavailable,
		},
		{
			name: "missing observations remain unknown",
			checks: telemetry.WordPressHealthChecks{
				Website:        telemetry.WordPressCheckUnknown,
				PublicRESTAPI:  telemetry.WordPressCheckUnknown,
				Authentication: telemetry.WordPressCheckUnknown,
				Permissions:    telemetry.WordPressCheckUnknown,
			},
			want: telemetry.WordPressOverallUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := telemetry.DeriveWordPressHealth(tt.checks); got != tt.want {
				t.Fatalf("DeriveWordPressHealth(%+v) = %q, want %q",
					tt.checks, got, tt.want)
			}
		})
	}
}
