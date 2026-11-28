package telemetry

// WordPressCheckStatus is the normalized outcome of one independent monitor
// probe. It deliberately contains no remote error text or response body.
type WordPressCheckStatus string

const (
	WordPressCheckHealthy            WordPressCheckStatus = "healthy"
	WordPressCheckUnavailable        WordPressCheckStatus = "unavailable"
	WordPressCheckUnknown            WordPressCheckStatus = "unknown"
	WordPressCheckTimeout            WordPressCheckStatus = "timeout"
	WordPressCheckInaccessible       WordPressCheckStatus = "inaccessible"
	WordPressCheckUnsupported        WordPressCheckStatus = "unsupported"
	WordPressCheckError              WordPressCheckStatus = "error"
	WordPressCheckInvalidCredentials WordPressCheckStatus = "invalid_credentials"
	WordPressCheckPermissionDenied   WordPressCheckStatus = "permission_denied"
	WordPressCheckNotConfigured      WordPressCheckStatus = "not_configured"
	WordPressCheckAPIUnavailable     WordPressCheckStatus = "api_unavailable"
	WordPressCheckTLSError           WordPressCheckStatus = "tls_error"
	WordPressCheckUnexpectedResponse WordPressCheckStatus = "unexpected_response"
)

// WordPressHealthChecks contains independent Website, public REST, auth and
// permission observations. NetworkProbe (including ICMP) is informational:
// its failure never overrides healthy HTTP/API observations.
type WordPressHealthChecks struct {
	Website        WordPressCheckStatus
	PublicRESTAPI  WordPressCheckStatus
	Authentication WordPressCheckStatus
	Permissions    WordPressCheckStatus
	NetworkProbe   WordPressCheckStatus
}

// WordPressOverallHealth is the public overall status for one site's current
// health. It is derived from fresh Website/REST/auth/permission checks only.
type WordPressOverallHealth string

const (
	WordPressOverallHealthy               WordPressOverallHealth = "healthy"
	WordPressOverallUnstable              WordPressOverallHealth = "unstable"
	WordPressOverallAuthenticationProblem WordPressOverallHealth = "authentication_problem"
	WordPressOverallPermissionProblem     WordPressOverallHealth = "permission_problem"
	WordPressOverallRESTAPIProblem        WordPressOverallHealth = "rest_api_problem"
	WordPressOverallUnavailable           WordPressOverallHealth = "unavailable"
	WordPressOverallUnknown               WordPressOverallHealth = "unknown"
)

// DeriveWordPressHealth applies precedence to independent check results.
// Missing/unsupported evidence is never interpreted as success. The caller is
// responsible for rejecting stale samples before calling this function.
func DeriveWordPressHealth(checks WordPressHealthChecks) WordPressOverallHealth {
	switch checks.Website {
	case WordPressCheckUnavailable:
		return WordPressOverallUnavailable
	case WordPressCheckHealthy:
	case WordPressCheckTimeout, WordPressCheckInaccessible, WordPressCheckError,
		WordPressCheckTLSError:
		return WordPressOverallUnstable
	default:
		return WordPressOverallUnknown
	}

	switch checks.PublicRESTAPI {
	case WordPressCheckUnavailable, WordPressCheckAPIUnavailable,
		WordPressCheckUnexpectedResponse, WordPressCheckTLSError:
		return WordPressOverallRESTAPIProblem
	case WordPressCheckHealthy:
	default:
		return WordPressOverallUnknown
	}

	switch checks.Authentication {
	case WordPressCheckInvalidCredentials:
		return WordPressOverallAuthenticationProblem
	case WordPressCheckHealthy:
	case WordPressCheckPermissionDenied:
		return WordPressOverallPermissionProblem
	case WordPressCheckNotConfigured, WordPressCheckUnknown:
		return WordPressOverallUnknown
	case WordPressCheckUnavailable, WordPressCheckAPIUnavailable,
		WordPressCheckTimeout, WordPressCheckTLSError:
		return WordPressOverallUnstable
	default:
		return WordPressOverallUnknown
	}

	switch checks.Permissions {
	case WordPressCheckPermissionDenied:
		return WordPressOverallPermissionProblem
	case WordPressCheckHealthy:
		return WordPressOverallHealthy
	case WordPressCheckNotConfigured, WordPressCheckUnknown:
		// Authentication and public REST are already established. Unknown
		// optional write capability must not turn a healthy read-only check
		// into an unknown site-health result.
		return WordPressOverallHealthy
	case WordPressCheckUnavailable, WordPressCheckAPIUnavailable,
		WordPressCheckTimeout, WordPressCheckTLSError:
		return WordPressOverallUnstable
	default:
		return WordPressOverallUnknown
	}
}
