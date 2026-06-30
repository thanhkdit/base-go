package repositories

import (
	"go-base-api/app/shared/dto"

	"gorm.io/gorm"
)

type BaseRepository[T any] struct {
	DB *gorm.DB
}

// NewBaseRepository initializes a BaseRepository with a given GORM DB instance.
func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{DB: db}
}

// WithTx creates a new instance of the repository with the transaction.
func (r *BaseRepository[T]) WithTx(tx *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{DB: tx}
}

// FindAll retrieves all records of a model.
func (r *BaseRepository[T]) FindAll() ([]T, error) {
	var result []T

	// Use reflection to find the slice type for the model T
	if err := r.DB.Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}

// FindByID retrieves a record by its id.
func (r *BaseRepository[T]) FindByID(id uint) (*T, error) {
	var entity T
	err := r.DB.First(&entity, id).Error
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

// FindWithRelationByID retrieves a record by its id.
func (r *BaseRepository[T]) FindWithRelationByID(id uint, relations []dto.RelationQuery) (*T, error) {
	var entity T
	query := r.DB

	for _, relation := range relations {
		if relation.Scope != nil {
			query = query.Preload(relation.Name, relation.Scope)
		} else {
			query = query.Preload(relation.Name)
		}
	}

	if err := query.First(&entity, id).Error; err != nil {
		return nil, err
	}

	return &entity, nil
}

// FindByIDs retrieves a record by its id.
func (r *BaseRepository[T]) FindByIDs(ids []uint) ([]T, error) {
	var entity []T

	err := r.DB.
		Where("id IN ?", ids).
		Find(&entity).
		Error

	if err != nil {
		return nil, err
	}

	return entity, nil
}

// Create adds a new record to the database.
func (r *BaseRepository[T]) Create(entity *T) error {
	return r.DB.Create(entity).Error
}

// Save updates an existing record in the database.
func (r *BaseRepository[T]) Save(entity *T) error {
	return r.DB.Save(entity).Error
}

func (r *BaseRepository[T]) Updates(entity *T) error {
	return r.DB.Updates(entity).Error
}

// Delete removes a record from the database by its ID.
func (r *BaseRepository[T]) Delete(id uint) error {
	return r.DB.Delete(new(T), id).Error
}

// Where adds conditions to the query.
func (r *BaseRepository[T]) Where(query string, args ...interface{}) *gorm.DB {
	return r.DB.Where(query, args...)
}

// WhereNot adds conditions to exclude records.
func (r *BaseRepository[T]) WhereNot(query string, args ...interface{}) *gorm.DB {
	return r.DB.Not(query, args...)
}

// Join performs a join query.
func (r *BaseRepository[T]) Join(query string, args ...interface{}) *gorm.DB {
	return r.DB.Joins(query, args...)
}

// FindWithQuery performs custom queries.
func (r *BaseRepository[T]) FindWithQuery(dest *[]T, queryFunc func(db *gorm.DB) *gorm.DB) error {
	return queryFunc(r.DB).Find(dest).Error
}
