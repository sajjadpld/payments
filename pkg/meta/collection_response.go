package meta

type (
	Pagination struct {
		Page       int64 `json:"page"`
		PerPage    int64 `json:"perPage"`
		PageCount  int64 `json:"pageCount"`
		TotalCount int64 `json:"totalCount"`
	}

	DomainCollectionRes[T any] struct {
		DomainData []T        `json:"domainData"`
		Paginator  Pagination `json:"paginator"`
	}
)

func NewCollectionRes[T any](page, perPage, total int64, data []T) *DomainCollectionRes[T] {
	res := make([]T, 0)

	if len(data) > 0 {
		res = append(res, data...)
	}

	return &DomainCollectionRes[T]{
		DomainData: res,
		Paginator: Pagination{
			Page:       page,
			PerPage:    perPage,
			PageCount:  int64(len(res)),
			TotalCount: total,
		},
	}
}

func (r *DomainCollectionRes[T]) GetDomainData() []T {
	return r.DomainData
}

func (r *DomainCollectionRes[T]) GetPaginator() Pagination {
	return r.Paginator
}

func (r *DomainCollectionRes[T]) GetPage() int64 {
	return r.Paginator.Page
}

func (r *DomainCollectionRes[T]) GetPerPage() int64 {
	return r.Paginator.PerPage
}

func (r *DomainCollectionRes[T]) GetPageCount() int64 {
	return r.Paginator.PageCount
}

func (r *DomainCollectionRes[T]) GetTotalCount() int64 {
	return r.Paginator.TotalCount
}
