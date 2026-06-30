package services

import (
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	settingRepo "go-base-api/app/modules/setting/repositories"
	"go-base-api/app/modules/users/models"
)

// AssignManagersDuringCreation assigns a manager to a new user.
func (s *AuthService) AssignManagersDuringCreation(tx *gorm.DB, userID int, userRole string, inputManagerID int) error {
	var managers string

	// Create a new SettingRepository instance using the transaction
	// Use the transaction 'tx' for all DB operations to ensure atomicity with user creation
	sRepo := settingRepo.NewSettingRepository(tx)

	// 1. Explicit Manager Check
	if inputManagerID > 0 {
		var manager models.Managers
		// Verify if 'status = 0' (Inactive) is essentially correct or if it should be Active (10).
		// Currently strictly replicating PHP legacy logic: Identity::STATUS_INACTIVE (often 0).
		const StatusInactive = 0

		err := tx.
			Where("id = ?", inputManagerID).
			Where("status = ?", StatusInactive).
			First(&manager).Error

		if err == nil {
			managers = strconv.Itoa(inputManagerID)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("error checking explicit manager: %w", err)
		}
	}

	// 2. Default Managers Fallback
	if managers == "" {
		var prefix string
		switch userRole {
		case "affiliate":
			prefix = "aff_"
		default:
			// No assignment for other roles
			return nil
		}

		// Get settings from DB
		defaultManagersParamName := prefix + "default_managers"
		settingManagers, err := sRepo.GetParamByName(defaultManagersParamName)
		if err == nil && settingManagers != nil {
			managers = settingManagers.ParamValue
		}

		randomModeParamName := prefix + "random_manager_enabled"
		settingRandom, err := sRepo.GetParamByName(randomModeParamName)

		// 3. Random Selection Logic
		if err == nil && settingRandom != nil && settingRandom.ParamValue == "1" {
			if managers != "" {
				managersArray := strings.Split(managers, ",")
				if len(managersArray) > 0 {
					r := rand.New(rand.NewSource(time.Now().UnixNano()))
					k := r.Intn(len(managersArray))
					managers = managersArray[k]
				}
			}
		}
	}

	// 4. Insert Logic
	if len(managers) > 0 {
		managerIDsStr := strings.Split(managers, ",")

		var assignments []models.UsersManagersAssignment

		for _, mIDStr := range managerIDsStr {
			mIDStr = strings.TrimSpace(mIDStr)
			if mIDStr == "" {
				continue
			}

			mID, err := strconv.Atoi(mIDStr)
			if err != nil {
				continue
			}

			// Must fetch Manager details (specifically their 'role')
			var mgr models.Managers
			if err := tx.Select("role").Where("id = ?", mID).First(&mgr).Error; err != nil {
				// If manager not found, skip insertion
				continue
			}

			assignments = append(assignments, models.UsersManagersAssignment{
				UserID:      uint(userID),
				UserRole:    userRole,
				ManagerID:   uint(mID),
				ManagerRole: mgr.Role,
			})
		}

		if len(assignments) > 0 {
			if err := tx.Create(&assignments).Error; err != nil {
				return fmt.Errorf("failed to insert manager assignments: %w", err)
			}
		}
	}

	return nil
}
