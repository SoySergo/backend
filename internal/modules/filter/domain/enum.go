package filterDomain

type SortEnum string

const (
	SortByDateCreate SortEnum = "date_create"
	SortByDateUpdate SortEnum = "date_update"
	SortByPrice      SortEnum = "price"
	SortByArea       SortEnum = "area"
)

type OrderEnum string

const (
	OrderAsc  OrderEnum = "asc"
	OrderDesc OrderEnum = "desc"
)

type MarkerFromFilterTypeEnum string

const (
	MarkerNoView  MarkerFromFilterTypeEnum = "no-view"
	MarkerView    MarkerFromFilterTypeEnum = "view"
	MarkerLike    MarkerFromFilterTypeEnum = "like"
	MarkerDislike MarkerFromFilterTypeEnum = "dislike"
	MarkerAll     MarkerFromFilterTypeEnum = "all"
)
