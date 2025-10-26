package status

type HttpMappedStatus string

// general

const (
	Success      HttpMappedStatus = "resp_done"
	Created      HttpMappedStatus = "create_done"
	Updated      HttpMappedStatus = "update_done"
	Deleted      HttpMappedStatus = "delete_done"
	Validate     HttpMappedStatus = "validation_err"
	NotFound     HttpMappedStatus = "not_found"
	Failed       HttpMappedStatus = "resp_fail"
	Unauthorized HttpMappedStatus = "unauthorized"
	Conflict     HttpMappedStatus = "conflict"
	Forbidden    HttpMappedStatus = "forbidden"
)

// custom

const UserExist HttpMappedStatus = "username_exist"
