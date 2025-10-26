package meta

import (
	"github.com/gin-gonic/gin"
	"payments/pkg/validator"
	"reflect"
	"strings"
)

type IRequestConvertible[D any] interface {
	ToDomain() *D
}

// ReqBodyToDomain binds the request body and evaluates that by `GO Validator`
func ReqBodyToDomain[R IRequestConvertible[D], D any](ctx *gin.Context) (entity *D, err error) {
	var body R
	if err = ctx.Bind(&body); err != nil {
		return
	}

	if err = validator.ValidateRequestDto(ctx, body); err != nil {
		return
	}

	entity = body.ToDomain()

	return
}

func ReqQueryParamToDomain[T, K any](ctx *gin.Context, fn func(*T) *K) (entity *K, err error) {
	var params T

	if err = ctx.Bind(&params); err != nil {
		return
	}

	if err = validator.ValidateRequestDto(ctx, params); err != nil {
		return
	}

	entity = fn(&params)

	return
}

func ReqHeaderToDomain[T, K any](ctx *gin.Context, fn func(*T) *K) (entity *K, err error) {
	var headers T

	err = mapHeadersToStruct(ctx, &headers)
	if err != nil {
		return
	}

	if err = validator.ValidateRequestDto(ctx, headers); err != nil {
		return
	}

	entity = fn(&headers)

	return
}

// HELPERS

// mapHeadersToStruct: match and map the headers' values to the referenced struct JSON tags
func mapHeadersToStruct(ctx *gin.Context, dest interface{}) error {
	// Get the type and value of the struct
	v := reflect.ValueOf(dest).Elem()
	t := v.Type()

	// Iterate over the struct fields
	for i := 0; i < v.NumField(); i++ {
		// Get the field's JSON tag
		jsonTag := t.Field(i).Tag.Get("json")
		if jsonTag == "" {
			continue
		}

		// Get the header value
		headerValue := ctx.GetHeader(jsonTag)

		//todo: handle other specific scenarios of secret tokens
		if strings.Contains(headerValue, "Bearer") || strings.Contains(headerValue, "bearer") {
			values := strings.Split(headerValue, " ")
			headerValue = values[1]
		}

		// Set the value if it's not empty
		if headerValue != "" {
			v.Field(i).SetString(headerValue)
		}
	}

	return nil
}
