package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
	affiliatesModels "go-base-api/app/modules/affiliate/models"
	affiliateRepositories "go-base-api/app/modules/affiliate/repositories"
	notificationModels "go-base-api/app/modules/notification/models"
	notificationServices "go-base-api/app/modules/notification/services"
	rankRepositories "go-base-api/app/modules/rank/repositories"
	settingRepositories "go-base-api/app/modules/setting/repositories"
	settingReferralRepositories "go-base-api/app/modules/setting_referral/repositories"
	settingReferralServices "go-base-api/app/modules/setting_referral/services"
	taskModels "go-base-api/app/modules/task/models"
	taskRepositories "go-base-api/app/modules/task/repositories"
	userActivityModels "go-base-api/app/modules/user_activity/models"
	userActivityRepositories "go-base-api/app/modules/user_activity/repositories"
	userHelper "go-base-api/app/modules/users/helpers"
	"go-base-api/app/modules/users/models"
	"go-base-api/app/modules/users/repositories"
	"go-base-api/app/modules/users/requests"
	"go-base-api/app/modules/users/requests/auth_requests"
	"go-base-api/app/shared/handlers/sso_handler"
	"go-base-api/app/shared/handlers/sso_handler/adapters"
	sharedServices "go-base-api/app/shared/services"
	coreModels "go-base-api/core/authentication/models"
	"go-base-api/global"
	"go-base-api/global/global_services"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthService struct {
	*sharedServices.BaseService[affiliatesModels.UsersAffiliates]
	AffiliateRepository       *affiliateRepositories.AffiliateRepository
	SettingReferralRepository *settingReferralRepositories.SettingReferralRepository
	SettingRepository         *settingRepositories.SettingRepository
	SettingReferralService    *settingReferralServices.SettingReferralService
	NotificationService       *notificationServices.NotificationService
	RankRepository            *rankRepositories.RankRepository
	UserActivityRepository    *userActivityRepositories.UserActivityRepository
	TaskRepository            *taskRepositories.TaskRepository
	UserOtpRepository         *repositories.UserOtpRepository
	QuestionRepository        *repositories.QuestionRepository
	AnswerRepository          *repositories.AnswerRepository
	UserAffiliateQuestionRepo *repositories.UserAffiliateQuestionRepository
}

// NewAuthService initializes a new AuthService.
func NewAuthService(
	affiliateRepo *affiliateRepositories.AffiliateRepository,
	settingReferralRepository *settingReferralRepositories.SettingReferralRepository,
	settingReferralService *settingReferralServices.SettingReferralService,
	notificationService *notificationServices.NotificationService,
	rankRepository *rankRepositories.RankRepository,
	userActivityRepository *userActivityRepositories.UserActivityRepository,
	taskRepository *taskRepositories.TaskRepository,
	userOtpRepository *repositories.UserOtpRepository,
	questionRepository *repositories.QuestionRepository,
	answerRepository *repositories.AnswerRepository,
	userAffiliateQuestionRepo *repositories.UserAffiliateQuestionRepository,
) *AuthService {
	return &AuthService{
		BaseService:               sharedServices.NewBaseService(affiliateRepo.BaseRepository),
		AffiliateRepository:       affiliateRepo,
		SettingReferralRepository: settingReferralRepository,
		SettingReferralService:    settingReferralService,
		NotificationService:       notificationService,
		RankRepository:            rankRepository,
		UserActivityRepository:    userActivityRepository,
		TaskRepository:            taskRepository,
		UserOtpRepository:         userOtpRepository,
		QuestionRepository:        questionRepository,
		AnswerRepository:          answerRepository,
		UserAffiliateQuestionRepo: userAffiliateQuestionRepo,
	}
}

func (s *AuthService) checkEmailExists(email string) bool {
	_, err := s.AffiliateRepository.GetAffiliateByEmail(email)

	return err == nil
}

// GetOtpRegister Generate otp for user.
func (s *AuthService) GetOtpRegister(c *gin.Context, email string) error {
	isEmailExists := s.checkEmailExists(email)
	if isEmailExists {
		return errors.New("Email đã tồn tại")
	}

	// Tạo mã OTP 6 số
	otp, err := helpers.RandomDigit(models.OtpLength)
	if err != nil {
		return err
	}

	key := s.getOtpRegisterCacheKey(email)
	err = global_services.CacheService.Set(key, otp, 2*time.Minute)
	if err != nil {
		return err
	}

	//Send mail
	data := struct {
		Otp string
	}{
		Otp: otp,
	}

	global_services.EmailService.SendEmail([]string{email}, "OTP Register tingX", "mail_otp.html", data)

	return nil
}

// HandleLoginSso
// Handle login sso.
//
// @param string idToken id_token to authenticate with firebase
// @param string source  String to get service auth (google, facebook, apple, ...)
//
// @return *models.User
func (s *AuthService) HandleLoginSso(c *gin.Context, input *auth_requests.LoginSsoRequest) (*coreModels.LoginResponse, error) {
	authHandler := sso_handler.AuthHandler{}

	userInfo, err := authHandler.Authenticate(input.Token, input.Source)
	if err != nil {
		return nil, err
	}
	email := userInfo.Email

	isNewUser := 0
	affiliate, err := s.AffiliateRepository.GetAffiliateByEmail(userInfo.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {

			if input.Answers == "" {
				return &coreModels.LoginResponse{}, nil
			}

			// We validate format here to maintain existing behavior of returning empty response on invalid format
			// although ideally this validation should happen inside HandleRegisterSso or be propagated.
			// Currently keeping behaviour: Check if parseable.
			_, err = s.parseAnswersString(input.Answers)
			if err != nil {
				return &coreModels.LoginResponse{}, nil
			}

			affiliate, err = s.HandleRegisterSso(c, userInfo, input)
			if err != nil {
				return nil, err
			}
			email = affiliate.Email
			isNewUser = 1
		} else {
			return nil, err
		}
	}

	c.Set("user", affiliate)

	loginResponse, err := coreModels.LoginSso(email)
	if err != nil {
		return nil, err
	}

	loginResponse.IsNewUser = isNewUser
	loginResponse.UserAffiliate = affiliate

	return loginResponse, nil
}

func (s *AuthService) HandleRegisterSso(c *gin.Context, userInfo *adapters.UserInfo, input *auth_requests.LoginSsoRequest) (*affiliatesModels.UsersAffiliates, error) {
	parts := strings.Split(userInfo.Name, " ")
	firstName := parts[0]
	lastName := strings.Join(parts[1:], " ")

	userAffiliate := &affiliatesModels.UsersAffiliates{
		Email:      userInfo.Email,
		Phone:      input.Phone,
		FirstName:  firstName,
		LastName:   lastName,
		ReferredBy: 0,

		ReferralCommission: 0,
	}

	if err := s.createNewUser(c, userAffiliate, input); err != nil {
		return nil, err
	}

	return userAffiliate, nil
}

func (s *AuthService) HandleZmzRegister(request *auth_requests.RegisterZmaRequest) (*affiliatesModels.UsersAffiliates, error) {
	err := s.validateDataZmaRegister(request)
	if err != nil {
		return nil, err
	}

	firstName, lastName := userHelper.GetFirstNameLastName(request.Name)
	hashedPassword, err := userHelper.HashedPassword(request.Password)
	if err != nil {
		return nil, err
	}

	userAffiliate := &affiliatesModels.UsersAffiliates{
		Email:              request.Email,
		Phone:              request.Phone,
		FirstName:          firstName,
		LastName:           lastName,
		ReferredBy:         0,
		ReferralCommission: 0,
		PasswordHash:       hashedPassword,
	}

	err = s.AffiliateRepository.CreateUserAffiliate(userAffiliate)
	if err != nil {
		return nil, err
	}

	return userAffiliate, nil
}

func (s *AuthService) HandleRegister(c *gin.Context, request *auth_requests.RegisterOtpRequest) (*affiliatesModels.UsersAffiliates, error) {
	// validateDataRegister now parses answers internally
	err := s.validateDataRegister(request)
	if err != nil {
		return nil, err
	}

	if !s.validateOtpByEmail(c, request.Email, request.Otp) {
		return nil, errors.New("otp is invalid")
	}

	firstName, lastName := userHelper.GetFirstNameLastName(request.Name)
	hashedPassword, err := userHelper.HashedPassword(request.Password)
	if err != nil {
		return nil, err
	}

	userAffiliate := &affiliatesModels.UsersAffiliates{
		Email:              request.Email,
		Phone:              request.Phone,
		FirstName:          firstName,
		LastName:           lastName,
		ReferredBy:         0,
		ReferralCommission: 0,
		PasswordHash:       hashedPassword,
	}

	if err := s.createNewUser(c, userAffiliate, request); err != nil {
		return nil, err
	}

	return userAffiliate, nil
}

func (s *AuthService) createNewUser(c *gin.Context, userAffiliate *affiliatesModels.UsersAffiliates, input auth_requests.ReferralInterface) error {
	answersStr := input.FieldAnswers()
	answers, err := s.parseAnswersString(answersStr)

	if err != nil {
		return err
	}

	return global.DB.Transaction(func(tx *gorm.DB) error {
		affiliateRepo := s.AffiliateRepository.WithTx(tx)
		userQRepo := s.UserAffiliateQuestionRepo.WithTx(tx)
		notifService := s.NotificationService.WithTx(tx)

		// Classify user type based on all survey answers.
		userAffiliate.UserType = userHelper.ClassifyUserType(answers)
		userAffiliate.IP = c.ClientIP()

		err := s.addReferralByData(userAffiliate, input)
		if err != nil {
			return err
		}

		err = affiliateRepo.CreateUserAffiliate(userAffiliate)
		if err != nil {
			return err
		}

		// Add user to mautic and assign to segment id (async, don't wait)
		go func() {
			if err := userHelper.AddUserToMautic(userAffiliate); err != nil {
				// Log error but don't fail the transaction
				fmt.Printf("Failed to add user to Mautic: %v\n", err)
			}
		}()

		if len(answers) > 0 {
			for idx, answerNo := range answers {
				questionNo := idx + 1

				// Skip empty answer (0 means not answered)
				if answerNo == 0 {
					continue
				}

				record := &models.UserAffiliateQuestion{
					UserID:     userAffiliate.ID,
					QuestionNo: questionNo,
					AnswerNo:   answerNo,
				}

				if err := userQRepo.Create(record); err != nil {
					return err
				}
			}
		}

		err = notifService.CreateNotificationReferral(c, input.FieldReferralBy(), userAffiliate)
		if err != nil {
			return err
		}

		// Assign Managers
		var managerID int
		if req, ok := input.(*auth_requests.RegisterOtpRequest); ok {
			managerID = req.Manager
		}

		// Assuming affiliate role for now since createNewUser uses UsersAffiliates model
		// If Advertisers reuse this, we might need to check the model or role.
		// Since userAffiliate is of type UsersAffiliates, role is "affiliate".
		if err := s.AssignManagersDuringCreation(tx, int(userAffiliate.ID), "affiliate", managerID); err != nil {
			return err
		}

		return nil
	})
}

func (s *AuthService) validateDataZmaRegister(request *auth_requests.RegisterZmaRequest) error {
	// Check email exist.
	affiliate := &affiliatesModels.UsersAffiliates{}
	err := s.AffiliateRepository.Where("email = ?", request.Email).Where("status NOT IN ?", []int{affiliatesModels.AffiliateStatusDelete, affiliatesModels.AffiliateStatusAdminDelete}).First(affiliate).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}

		return err
	}

	return errors.New("this phone already exists")
}

func (s *AuthService) validateDataRegister(request *auth_requests.RegisterOtpRequest) error {
	answers, err := s.parseAnswersString(request.Answers)
	if err != nil {
		return err
	}

	if err := s.validateSelection(answers); err != nil {
		return err
	}

	// Check email exist.
	affiliate := &affiliatesModels.UsersAffiliates{}
	err = s.AffiliateRepository.Where("email = ?", request.Email).Where("status NOT IN ?", []int{affiliatesModels.AffiliateStatusDelete, affiliatesModels.AffiliateStatusAdminDelete}).First(affiliate).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}

		return err
	}

	return errors.New("this email already exists")

}

// parseAnswersString converts a comma-separated string like "1,2,3"
// into a slice of ints ordered by question_no. Empty items become 0.
func (s *AuthService) parseAnswersString(answersStr string) ([]int, error) {
	parts := strings.Split(answersStr, ",")
	result := make([]int, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			result = append(result, 0)
			continue
		}

		val, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("invalid answers format")
		}

		result = append(result, val)
	}

	return result, nil
}

func (s *AuthService) validateSelection(answers []int) error {
	for idx, answerNo := range answers {
		questionNo := idx + 1

		// Skip empty answer (0 means not answered)
		if answerNo == 0 {
			continue
		}

		_, err := s.QuestionRepository.FindByQuestionNo(questionNo)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("question not found")
			}

			return err
		}

		_, err = s.AnswerRepository.FindByQuestionAndAnswerNo(questionNo, answerNo)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("answer not found")
			}

			return err
		}
	}

	return nil
}

// validateOtpByEmail Get otp by email and compare.
func (s *AuthService) validateOtpByEmail(c *gin.Context, email string, otp string) bool {
	key := s.getOtpRegisterCacheKey(email)

	storedOTP, err := global_services.CacheService.Get(key)

	if err != nil {
		return false
	}

	if storedOTP != otp {
		return false
	}

	_ = global_services.CacheService.Delete(key)

	return true
}

// addReferralByData Handle data before create user. Ex: referral_by, ...
func (s *AuthService) addReferralByData(userAffiliate *affiliatesModels.UsersAffiliates, input auth_requests.ReferralInterface) error {
	if input.FieldReferralBy() > 0 {
		referralSetting, err := s.SettingRepository.GetReferralProgramSetting()
		if err != nil || referralSetting == nil {
			return errors.New("no referral setting")
		}

		if referralSetting.ParamValue == strconv.Itoa(configs.StatusOn) {
			userSettingReferral, err := s.SettingReferralRepository.FindByAffiliateID(input.FieldReferralBy())

			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			if errors.Is(err, gorm.ErrRecordNotFound) {
				checkExpired := helpers.CheckExpirationDate(userSettingReferral.StartDate, userSettingReferral.EndDate)
				//TODO: add referral
				if checkExpired && userSettingReferral.AffReferralProgram == configs.StatusOn {
					userAffiliate.ReferredBy = input.FieldReferralBy()
					userAffiliate.ReferralCommission = userSettingReferral.AffReferralCommission
					userAffiliate.ReferralExp = userSettingReferral.AffReferralCommissionExp
					userAffiliate.ReferralType = userSettingReferral.AffReferralCommissionType
				}
			}
		}
	}

	return nil
}

func (s *AuthService) AddPointForReferralUserByID(c *gin.Context, affiliateID uint) error {
	// Get old rank.
	//oldUserRank, err := s.RankRepository.GetUserRank(affiliateID)
	//if err != nil {
	//	return err
	//}

	// Add point
	userActivity := userActivityModels.UserActivity{
		AffiliateID:          affiliateID,
		TaskID:               taskModels.TaskReferralID,
		StatusDinosPoint:     1,
		StatusDinosPointRank: 0,
	}
	err := s.UserActivityRepository.Create(&userActivity)
	if err != nil {
		return err
	}

	// Create notification mission complete.
	if s.TaskRepository.CheckStatusMission(1, 0, taskModels.TaskReferralID) {
		task, err := s.TaskRepository.FindByID(taskModels.TaskReferralID)
		if err == nil {
			newAttributes := map[string]interface{}{
				"dinos":       userActivity.Point,
				"detail_task": task.Descrision,
			}
			jsonNewAttributes, err := json.Marshal(newAttributes)
			if err != nil {
				return err
			}

			dataNotification := notificationModels.Notification{
				Title:         "Mission complete",
				AffiliateID:   affiliateID,
				ControllerID:  notificationModels.ControllerMission,
				ActionID:      notificationModels.ActionMissionComplete,
				NewAttributes: string(jsonNewAttributes),
				AuthorRole:    coreModels.RoleIDs[coreModels.BaseAffiliate],
				AuthorID:      helpers.GetCurrentUser(c).ID, //TODO: user login id
			}

			err = s.NotificationService.CreateNotification(&dataNotification)
			if err != nil {
				return err
			}
		}
	}

	// Get new rank
	//newUserRank, err := s.RankRepository.GetUserRank(affiliateID)
	//if err != nil {
	//	return err
	//}

	// Create notification change rank
	//err = s.NotificationService.CreateNotificationChangeRank(c, affiliateID, oldUserRank, newUserRank)
	//if err != nil {
	//	return err
	//}

	return nil
}

// GetOtpResetPassword a
func (s *AuthService) GetOtpResetPassword(c *gin.Context, in *auth_requests.GenOTPResetPasswordInput) error {
	// Check email exists
	var count int64
	global.DB.Model(&models.Affiliates{}).Where("email = ?", in.Email).Count(&count)
	if count < 1 {
		return fmt.Errorf("email not exists")
	}
	// Tạo mã OTP
	otp, err := helpers.RandomDigit(models.OtpLength)
	if err != nil {
		return err
	}
	// Lưu OTP vào Redis
	key := s.genOTPResetPasswordRedisKey(in.Email)
	err = global_services.CacheService.Set(key, otp, 2*time.Minute)
	if err != nil {
		return err
	}
	// Gửi email OTP
	s.sendResetPasswordOTPEmail(in.Email, otp)
	return nil
}

func (s *AuthService) getOtpRegisterCacheKey(email string) string {
	return fmt.Sprintf("register_otp_%s", email)
}

func (s *AuthService) genOTPResetPasswordRedisKey(email string) string {
	return fmt.Sprintf("reset_password_otp_%s", email)
}

func (s *AuthService) genTokenResetPasswordRedisKey(token string) string {
	return fmt.Sprintf("reset_password_token_%s", token)
}

func (s *AuthService) sendResetPasswordOTPEmail(email string, otp string) {
	data := struct {
		Otp string
	}{
		Otp: otp,
	}

	global_services.EmailService.SendEmail([]string{email}, "OTP Reset Password tingX", "mail_otp_reset_password.html", data)
}

func (s *AuthService) ValidateResetPasswordOTP(c *gin.Context, in *auth_requests.ValidOTPResetPasswordInput) (string, error) {
	// get OTP in Redis
	key := s.genOTPResetPasswordRedisKey(in.Email)
	storedOTP, err := global_services.CacheService.Get(key)
	if err != nil {
		return "", fmt.Errorf("the OTP is incorrect or has expired: %s", in.Otp)
	}
	// check OTP
	if storedOTP != in.Otp {
		return "", fmt.Errorf("the OTP is incorrect")
	}
	// xoá OTP trong redis
	err = global_services.CacheService.Delete(key)
	if err != nil {
		return "", err
	}
	// Gen token
	intOtp, err := strconv.ParseUint(storedOTP, 0, 0)
	if err != nil {
		return "", err
	}
	uintOtp := uint(intOtp)
	token := coreModels.GenerateToken(uintOtp, in.Email)
	// Save token to Redis
	tokenKey := s.genTokenResetPasswordRedisKey(in.Email)
	err = global_services.CacheService.Set(tokenKey, token, 5*time.Minute)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *AuthService) ResetPasswordOtp(c *gin.Context, in *auth_requests.ResetPasswordInput) error {
	// check token exists
	key := s.genTokenResetPasswordRedisKey(in.Email)
	foundToken, err := global_services.CacheService.Get(key)
	if err != nil {
		return fmt.Errorf("the operation has timed out")
	}
	// check match token
	if foundToken != in.Token {
		return fmt.Errorf("token not match")
	}
	// delete token in Redis
	_ = global_services.CacheService.Delete(key)
	// gen hasPassword and Update.
	hashedPassword, err := userHelper.HashedPassword(in.Password)
	if err != nil {
		return err
	}
	userToUpdate := affiliatesModels.UsersAffiliates{
		PasswordHash: hashedPassword, // only update Password
	}
	if err := s.AffiliateRepository.
		Where("email = ?", in.Email).
		Updates(&userToUpdate).Error; err != nil {
		return err
	}
	return nil
}

func (s *AuthService) UpdatePassword(c *gin.Context, input *requests.UpdatePasswordRequest) error {
	currentUser := helpers.GetCurrentUser(c)

	// Lấy thông tin người dùng từ cơ sở dữ liệu
	var user affiliatesModels.UsersAffiliates
	if err := s.AffiliateRepository.
		Where("email = ?", currentUser.Email).
		First(&user).Error; err != nil {
		return err // Người dùng không tồn tại
	}

	// Kiểm tra mật khẩu hiện tại có khớp không
	if !userHelper.CheckPasswordHash(input.CurrentPassword, user.PasswordHash) {
		return errors.New("current password is incorrect")
	}

	hashedPassword, err := userHelper.HashedPassword(input.NewPassword)
	if err != nil {
		return err
	}

	userToUpdate := affiliatesModels.UsersAffiliates{
		PasswordHash: hashedPassword, // only update Password
	}
	if err := s.AffiliateRepository.
		Where("email = ?", currentUser.Email).
		Updates(&userToUpdate).Error; err != nil {
		return err
	}

	return nil
}

// HandleGuestLogin handles login for guest mode users
func (s *AuthService) HandleGuestLogin(c *gin.Context, input *auth_requests.GuestLoginRequest) (*coreModels.LoginResponse, error) {
	// Validate credentials for guest mode - using constants
	if input.Email != configs.GuestEmail || input.Password != configs.GuestPassword {
		return nil, fmt.Errorf("invalid guest credentials")
	}

	// Check if guest account exists
	affiliate, err := s.AffiliateRepository.GetAffiliateByEmail(input.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("guest account does not exist")
		}
		return nil, err
	}

	c.Set("user", affiliate)

	// Get guest login token
	loginResponse, err := coreModels.Login(input.Email, input.Password)
	if err != nil {
		return nil, err
	}

	return loginResponse, nil
}
