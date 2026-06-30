package services

import (
	"go-base-api/app/modules/banner/requests/banner_requests"
	"go-base-api/app/shared/dto"
	"go-base-api/app/shared/repositories"
	"reflect"

	"gorm.io/gorm"
)

// SearchCondition định nghĩa một điều kiện tìm kiếm
type SearchCondition struct {
	Field    string
	Value    interface{}
	Operator string // Có thể là "=", "LIKE", ">", "<", ">=", "<="
}

type BaseService[T any] struct {
	Repo       *repositories.BaseRepository[T]
	ApiService *ApiService
}

// NewBaseService initializes a BaseService with a given BaseRepository.
func NewBaseService[T any](repo *repositories.BaseRepository[T]) *BaseService[T] {
	var service *ApiService = NewApiService()

	return &BaseService[T]{
		Repo:       repo,
		ApiService: service,
	}
}

// extractSearchConditions tự động tạo SearchCondition từ struct dựa vào tag form và operator
func extractSearchConditions(query interface{}) []SearchCondition {
	conditions := make([]SearchCondition, 0)

	v := reflect.ValueOf(query)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i).Interface()

		// Bỏ qua các trường pagination
		if field.Name == "Page" || field.Name == "PageSize" {
			continue
		}

		// Kiểm tra tag form và operator
		if formTag := field.Tag.Get("form"); formTag != "" {
			operator := field.Tag.Get("operator")
			if operator == "" {
				operator = "=" // Mặc định là equal nếu không specified
			}

			// Với string, chỉ thêm nếu không rỗng
			if str, ok := value.(string); ok {
				if str != "" {
					// Xử lý đặc biệt cho LIKE
					if operator == "LIKE" {
						value = "%" + str + "%"
					}
					conditions = append(conditions, SearchCondition{
						Field:    formTag,
						Value:    value,
						Operator: operator,
					})
				}
				continue
			}

			// Với các kiểu khác, kiểm tra zero value
			if !reflect.DeepEqual(value, reflect.Zero(reflect.TypeOf(value)).Interface()) {
				conditions = append(conditions, SearchCondition{
					Field:    formTag,
					Value:    value,
					Operator: operator,
				})
			}
		}
	}

	return conditions
}

// ApplySearchConditions áp dụng nhiều điều kiện tìm kiếm vào query
func ApplySearchConditions(db *gorm.DB, query *banner_requests.ListBannerRequest) *gorm.DB {
	conditions := extractSearchConditions(query)

	for _, condition := range conditions {
		if condition.Value != nil {
			switch condition.Operator {
			case "LIKE":
				db = db.Where(condition.Field+" LIKE ?", condition.Value)
			case ">":
				db = db.Where(condition.Field+" > ?", condition.Value)
			case "<":
				db = db.Where(condition.Field+" < ?", condition.Value)
			case ">=":
				db = db.Where(condition.Field+" >= ?", condition.Value)
			case "<=":
				db = db.Where(condition.Field+" <= ?", condition.Value)
			default:
				db = db.Where(condition.Field+" = ?", condition.Value)
			}
		}
	}
	return db
}

// FindAll retrieves all records via the repository.
func (s *BaseService[T]) FindAll() ([]T, error) {
	return s.Repo.FindAll()
}

// FindByID retrieves a single record by its ID.
func (s *BaseService[T]) FindByID(id uint) (*T, error) {
	return s.Repo.FindByID(id)
}

// FindWithRelationByID retrieves a single record by its ID.
func (s *BaseService[T]) FindWithRelationByID(id uint, relations []dto.RelationQuery) (*T, error) {
	return s.Repo.FindWithRelationByID(id, relations)
}

// Create adds a new record.
func (s *BaseService[T]) Create(entity *T) error {
	return s.Repo.Create(entity)
}

// Updates modifies an existing record.
func (s *BaseService[T]) Updates(entity *T) error {
	return s.Repo.Updates(entity)
}

// Delete removes a record by its ID.
func (s *BaseService[T]) Delete(id uint) error {
	return s.Repo.Delete(id)
}
