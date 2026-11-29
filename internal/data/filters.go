package data

import (
	"fmt"
	"slices"
	"strings"

	"greenlight.kotbarsik96.net/internal/validator"
)

type Filters struct {
	Page         int
	PageSize     int
	Sort         string
	SortSafeList []string
}

func ValidateFilters(v validator.Validator, f Filters) {
	v.Check(f.Page >= 1, "page", "минимальное значение для параметра page: 1")
	v.Check(f.Page <= 10_000_000, "page", "максимальное значение для параметра page: 10000000 (10.000.000)")

	v.Check(f.PageSize >= 1, "page_size", "минимальное значение для параметра page_size: 1")
	v.Check(f.PageSize <= 100, "page_size", "максимальное значение для параметра page_size: 100")

	v.Check(validator.PermittedValue(f.Sort, f.SortSafeList...), "sort", fmt.Sprintf("допустимые значения для параметра sort: %v (передано: %s)", strings.Join(f.SortSafeList, ", "), f.Sort))
}

// проверяет, что в поле Sort находится безопасное известное значение
// и возвращает его, убирая "-" с начала строки
func (f Filters) sortColumn() string {
	if slices.Contains(f.SortSafeList, f.Sort) {
		return strings.TrimPrefix(f.Sort, "-")
	}

	panic(fmt.Sprintf("опасный параметр sort: %s", f.Sort))
}

func (f Filters) sortDirection() string {
	if strings.HasPrefix(f.Sort, "-") {
		return "DESC"
	}

	return "ASC"
}

func (f Filters) limit() int {
	return f.PageSize
}

func (f Filters) offset() int {
	return (f.Page - 1) * f.PageSize
}

type Metadata struct {
	CurrentPage  int `json:"current_page,omitzero"`
	PageSize     int `json:"page_size,omitzero"`
	FirstPage    int `json:"first_page,omitzero"`
	LastPage     int `json:"last_page,omitzero"`
	TotalRecords int `json:"total_records,omitzero"`
}

func calculateMetadata(totalRecords, page, pageSize int) Metadata {
	if totalRecords == 0 {
		return Metadata{}
	}

	return Metadata{
		CurrentPage:  page,
		PageSize:     pageSize,
		FirstPage:    1,
		LastPage:     (totalRecords - 1) / pageSize,
		TotalRecords: totalRecords,
	}
}
