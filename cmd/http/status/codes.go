package status

import "net/http"

var MappedStatuses = map[HttpMappedStatus]int{
	// general
	Success:      http.StatusOK,
	Created:      http.StatusCreated,
	Updated:      http.StatusNoContent,
	Deleted:      http.StatusOK,
	Validate:     http.StatusUnprocessableEntity,
	Failed:       http.StatusBadRequest,
	NotFound:     http.StatusNotFound,
	Unauthorized: http.StatusUnauthorized,
	Conflict:     http.StatusConflict,
	Forbidden:    http.StatusForbidden,
	// custom
	UserExist: http.StatusConflict,
}
