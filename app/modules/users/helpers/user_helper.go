package helpers

import (
	"fmt"
	"go-base-api/app/configs"
	affiliatesModels "go-base-api/app/modules/affiliate/models"
	"go-base-api/app/modules/users/models"
	"go-base-api/app/shared/services/third_services"
)

func ClassifyUserType(answers []int) uint8 {
	// answers slice is ordered by question_no (1-based).
	// We use the answer for question_no = 2 to classify user -> index 1.
	if len(answers) <= 1 {
		return models.UserTypeF0
	}

	answerNoForQuestion2 := answers[1]

	switch answerNoForQuestion2 {
	case models.AnswerNo1:
		return models.UserTypeF0 // F0
	case models.AnswerNo2, models.AnswerNo3:
		return models.UserTypeF1 // F1
	case models.AnswerNo4, models.AnswerNo5:
		return models.UserTypeF2 // F2
	case models.AnswerNo6:
		return models.UserTypeF3 // F3
	default:
		return models.UserTypeF0
	}
}

// AddUserToMautic adds a user to Mautic and assigns them to the appropriate segment
func AddUserToMautic(userAffiliate *affiliatesModels.UsersAffiliates) error {
	var segmentId uint

	switch userAffiliate.UserType {
	case models.UserTypeF0:
		segmentId = configs.MauticSegmentTingxUserTypeF0
	case models.UserTypeF1:
		segmentId = configs.MauticSegmentTingxUserTypeF1
	case models.UserTypeF2:
		segmentId = configs.MauticSegmentTingxUserTypeF2
	case models.UserTypeF3:
		segmentId = configs.MauticSegmentTingxUserTypeF3
	default:
		segmentId = configs.MauticSegmentTingxUserTypeF0
	}

	// Initialize Mautic service
	mauticService := third_services.NewMauticService()

	// Prepare contact data
	contactData := third_services.MauticContact{
		Firstname:          userAffiliate.FirstName,
		Lastname:           userAffiliate.LastName,
		Email:              userAffiliate.Email,
		IpAddress:          userAffiliate.IP,
		Country:            configs.MauticCountryVietnam,
		OverwriteWithBlank: true,
	}

	// Create contact in Mautic
	contact, err := mauticService.CreateContact(contactData)
	if err != nil {
		return fmt.Errorf("failed to create contact in Mautic: %w", err)
	}

	// Add contact to segment
	err = mauticService.AddContactToSegment(configs.MauticSegmentTingxAll, contact.Contact.ID)
	if err != nil {
		return fmt.Errorf("failed to add contact to segment tingx all: %w", err)
	}

	if contact != nil && contact.Contact.ID > 0 {
		err = mauticService.AddContactToSegment(segmentId, contact.Contact.ID)
		if err != nil {
			return fmt.Errorf("failed to add contact to segment user type: %w", err)
		}
	}

	return nil
}
