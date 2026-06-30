package models

type Notification struct {
	ID            uint   `json:"id" gorm:"primaryKey"`
	Title         string `json:"title"`
	ControllerID  uint8  `json:"controller_id"`
	ActionID      uint8  `json:"action_id"`
	ObjectID      string `json:"object_id"`
	OldAttributes string `json:"old_attributes"`
	NewAttributes string `json:"new_attributes"`
	AffiliateID   uint   `json:"affiliate_id"`
	OwnerID       uint   `json:"owner_id"`
	Level         uint8  `json:"level"`
	Image         string `json:"image"`
	AuthorID      uint   `json:"author_id"`
	AuthorRole    uint   `json:"author_role"`
	Created       int64  `json:"created"`
	Updated       int64  `json:"updated"`
	OldUnit       string `json:"old_unit"`
	NewUnit       string `json:"new_unit"`
}

// TableName Table name.
func (Notification) TableName() string {
	return "notifications"
}

var Title = map[string]string{
	"NewReferral": "New referral",
}

var ParamNames = map[string]string{
	"AffReferralProgram": "aff_referral_program",
}

const (
	ControllerAnnouncements   = 1
	ControllerConversion      = 2
	ControllerBillingInvoices = 3
	ControllerReferrals       = 4
	ControllerOffers          = 5
	ControllerGoal            = 6
	ControllerLandingPage     = 7
	ControllerTools           = 8

	ControllerMission = 9
	LevelUp           = 10
	LevelDown         = 11

	ActionAdd                    = 1
	ActionEdit                   = 2
	ActionDelete                 = 3
	ActionNewReferrals           = 4
	ActionAboutToExpireReferral  = 5
	ActionExpireReferral         = 6
	ActionConversionChangeStatus = 7
	ActionInvoicesChangeStatus   = 8
	ActionInvoicesHasBeenPaid    = 9
	ActionAllowedAffiliates      = 10
	ActionDeniedAffiliates       = 11
	ActionReferralOn             = 12
	ActionReferralOff            = 13
	ActionsToolsApiAccessOn      = 14
	ActionsToolsApiAccessOff     = 15

	ActionUpdateDescription       = 16
	ActionCommissionExpire        = 17
	ActionCommissionAboutToExpire = 18

	ActionMissionComplete = 19
	ActionChangeRank      = 20
	ActionCloseOffer      = 21
)
