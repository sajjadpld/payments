package meta

import (
	"github.com/gin-gonic/gin"
	st "payments/cmd/http/status"
	"payments/internal/adapter/locale"
)

type Error struct {
	Msg st.HttpMappedStatus
	Err error
}

func ServiceErr(msg st.HttpMappedStatus, err ...error) *Error {
	se := &Error{Msg: msg}
	if len(err) > 0 {
		se.Err = err[0]
	}

	return se
}

type (
	Result struct {
		Status  int         `json:"status"`
		Message string      `json:"message"`
		Data    interface{} `json:"data,omitempty"`
		Error   string      `json:"error,omitempty"`
	}

	Response struct {
		l   locale.ILocale
		ctx *gin.Context
		Result
	}
)

func Resp(c *gin.Context, l locale.ILocale) *Response {
	resp := &Response{}
	resp.l = l
	resp.ctx = c
	resp.Result.Data = make(map[string]interface{})

	return resp
}

func (r *Response) Status(status st.HttpMappedStatus) *Response {
	r.Result.Status = st.MappedStatuses[status]
	r.Result.Message = r.l.Get(string(status))
	return r
}

func (r *Response) Msg(message string) *Response {
	if len(message) > 0 {
		r.Result.Message = message
	}

	return r
}

func (r *Response) Data(data interface{}) *Response {
	r.Result.Data = data
	return r
}

func (r *Response) Err(err error) *Response {
	r.Result.Error = err.Error()
	return r
}

func (r *Response) ServiceErr(se *Error) *Response {
	r.Result.Status = st.MappedStatuses[se.Msg]
	r.Result.Message = r.l.Get(string(se.Msg))

	if se.Err != nil {
		r.Result.Error = se.Err.Error()
	}

	return r
}

func (r *Response) Json() {
	if r.Result.Status == 0 {
		r.Status(st.Success)
	}

	r.ctx.JSON(r.Result.Status, r.Result)
	return
}
