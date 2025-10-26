package meta

import (
	"github.com/gin-gonic/gin"
	"strconv"
)

const (
	defaultPageLimitValue  = 10
	defaultPageNumberValue = 1
	defaultPageOrder       = "create_at"
	defaultPageSort        = "desc"
)

type (
	paginateReq struct {
		limit int
		page  int
	}

	DomainCollectionReq[T any] struct {
		paginateReq
		order string
		sort  string
		qry   T
	}
)

func NewCollectionReq[T any](ctx *gin.Context, qry T) *DomainCollectionReq[T] {
	return &DomainCollectionReq[T]{
		paginateReq: paginateReq{
			limit: pageLimitParam(ctx),
			page:  pageNumberParam(ctx),
		},
		order: orderParam(ctx),
		sort:  sortParam(ctx),
		qry:   qry,
	}
}

func (r *DomainCollectionReq[T]) GetLimit() int {
	return r.limit
}

func (r *DomainCollectionReq[T]) GetPage() int {
	return r.page
}

func (r *DomainCollectionReq[T]) GetOffset() int {
	return (r.page - 1) * r.limit
}

func (r *DomainCollectionReq[T]) GetOrder() string {
	return r.order
}

func (r *DomainCollectionReq[T]) GetSort() string {
	return r.sort
}

func (r *DomainCollectionReq[T]) GetQry() T {
	return r.qry
}

// HELPERS

func pageLimitParam(ctx *gin.Context) int {
	if val, ok := ctx.GetQuery("limit"); ok {
		v, err := strconv.Atoi(val)
		if err != nil {
			return defaultPageLimitValue
		}

		return v
	}

	return defaultPageLimitValue
}

func pageNumberParam(ctx *gin.Context) int {
	if val, ok := ctx.GetQuery("page"); ok {
		v, err := strconv.Atoi(val)
		if err != nil {
			return defaultPageNumberValue
		}

		return v
	}
	return defaultPageNumberValue
}

func orderParam(ctx *gin.Context) string {
	if val, ok := ctx.GetQuery("order"); ok {
		return val
	}
	return defaultPageOrder
}

func sortParam(ctx *gin.Context) string {
	if val, ok := ctx.GetQuery("sort"); ok {
		return val
	}
	return defaultPageSort
}
