package partials

const (
	alertKindSuccess = "success"
	alertKindInfo    = "info"
	alertKindWarning = "warning"
	alertKindError   = "error"
)

func alertRole(kind string) string {
	switch kind {
	case alertKindError:
		return "alert"
	case alertKindSuccess, alertKindInfo, alertKindWarning:
		return "status"
	default:
		return "status"
	}
}
