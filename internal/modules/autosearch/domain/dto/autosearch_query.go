package autoSearchDomainDTO

import "time"

type AutoSearchQueryParams struct {
	Sort      string     `query:"sort"`       // Поле сортировки (например, "date")
	Order     string     `query:"order"`      // Порядок ("asc" или "desc")
	DateStart *time.Time `query:"date_start"` // Начальная дата (ISO8601 с TZ)
	DateEnd   *time.Time `query:"date_end"`   // Конечная дата (ISO8601 с TZ)
	FilterID  *int64     `query:"filter_id"`  // ID фильтра, если есть
	Page      int        `query:"page"`
	Lang      string     `query:"lang"`
}
