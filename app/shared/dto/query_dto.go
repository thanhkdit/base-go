package dto

import "gorm.io/gorm"

type RelationQuery struct {
	Name  string
	Scope func(db *gorm.DB) *gorm.DB
}
