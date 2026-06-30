package types

import "gorm.io/gorm"

// Định nghĩa một struct đại diện cho Migration
type Migration struct {
	Name string
	Up   func(*gorm.DB) error
	Down func(*gorm.DB) error
}
