package services

import (
	"context"
	"fmt"
	"go-base-api/app/configs"
	"go-base-api/app/modules/offer/models"
	"go-base-api/app/modules/offer/repositories"
	"go-base-api/app/modules/offer/requests"
	"go-base-api/app/shared/dto"
	"go-base-api/app/shared/services"
	"go-base-api/global"
	"go-base-api/global/global_services"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gorm.io/gorm"
)

type OfferService struct {
	*services.BaseService[models.Offer]
	OfferRepository *repositories.OfferRepository
	TagRepository   *repositories.TagRepository
}

func NewOfferService(
	offerRepository *repositories.OfferRepository,
	tagRepository *repositories.TagRepository,
) *OfferService {
	return &OfferService{
		BaseService:     services.NewBaseService(offerRepository.BaseRepository),
		OfferRepository: offerRepository,
		TagRepository:   tagRepository,
	}
}

func (s *OfferService) GetOffers(req requests.GetOffersRequest, page int, perPage int, lang string) ([]models.Offer, interface{}, error) {
	offers, meta, err := s.OfferRepository.GetOffers(req, page, perPage, lang)

	if err != nil {
		return nil, nil, err
	}

	return offers, meta, nil
}

func (s *OfferService) GetOffersList(page int, perPage int, sortField string, sortDirection string, search string) ([]models.Offer, interface{}, error) {
	offers, meta, err := s.OfferRepository.GetOffersList(page, perPage, sortField, sortDirection, search)
	if err != nil {
		return nil, nil, err
	}

	return offers, meta, nil
}

func (s *OfferService) GetTagsInCategoryInsurance() ([]models.Tag, error) {
	tags, err := s.OfferRepository.GetTagsInCategoryInsurance()
	if err != nil {
		return nil, err
	}

	return tags, nil
}

func (s *OfferService) GetOffersByCategory(category configs.OfferCategory, search string, isFeatured *int, page int, perPage int, lang string) ([]models.Offer, interface{}, error) {
	offers, meta, err := s.OfferRepository.GetOffersByCategory(category, search, isFeatured, page, perPage, lang)

	if err != nil {
		return nil, nil, err
	}

	return offers, meta, nil
}

func (s *OfferService) GetOffersInsuranceByTag(tagID string, input requests.GetOffersByTagRequest, page int, perPage int, lang string) ([]models.Offer, interface{}, error) {
	offers, meta, err := s.OfferRepository.GetOffersInsuranceByTag(tagID, input, page, perPage, lang)
	if err != nil {
		return nil, nil, err
	}

	return offers, meta, nil
}

func (s *OfferService) GetOfferSteps(offerId uint) ([]models.OfferStep, error) {
	steps, err := s.OfferRepository.GetOfferSteps(offerId)
	if err != nil {
		return nil, err
	}

	return steps, nil
}

func (s *OfferService) GetPromptSettingByOfferId(offerId string) (models.OfferPromptSetting, error) {
	offerPromptSetting, err := s.OfferRepository.GetPromptSettingByOfferId(offerId)
	if err != nil {
		return models.OfferPromptSetting{}, err
	}

	return offerPromptSetting, nil
}

// GetKeyGenerationPostLimit returns the cache key for post generation limits
func (s OfferService) GetKeyGenerationPostLimit(userID uint, offerID string) (string, string) {
	perOfferKey := fmt.Sprintf("genpost:%d:%s", userID, offerID)
	dailyKey := fmt.Sprintf("genpost:daily:%d:%s", userID, time.Now().Format("2006-01-02"))

	return perOfferKey, dailyKey
}

// GetPostGenerationLimit returns remaining per-offer and daily generation counts for a user and offer
func (s *OfferService) GetPostGenerationLimit(userID uint, offerID string) (offerRemaining int, dailyRemaining int) {
	perOfferKey := fmt.Sprintf("genpost:%d:%s", userID, offerID)
	dailyKey := fmt.Sprintf("genpost:daily:%d:%s", userID, time.Now().Format("2006-01-02"))
	count := 0
	if countStr, _ := global_services.CacheService.Get(perOfferKey); countStr != "" {
		fmt.Sscanf(countStr, "%d", &count)
	}
	dailyCount := 0
	if dailyStr, _ := global_services.CacheService.Get(dailyKey); dailyStr != "" {
		fmt.Sscanf(dailyStr, "%d", &dailyCount)
	}
	offerRemaining = configs.LimitGeneratePostPerOffer - count
	if offerRemaining < 0 {
		offerRemaining = 0
	}
	dailyRemaining = configs.LimitGeneratePostPerDay - dailyCount
	if dailyRemaining < 0 {
		dailyRemaining = 0
	}
	return offerRemaining, dailyRemaining
}

func (s *OfferService) IncreaseGenerationPostLimit(userID uint, offerId string) (bool, error) {
	perOfferKey := fmt.Sprintf("genpost:%d:%s", userID, offerId)
	dailyKey := fmt.Sprintf("genpost:daily:%d:%s", userID, time.Now().Format("2006-01-02"))

	// Incr per-offer
	perOfferCount, err := global_services.CacheService.Incr(perOfferKey)
	if err != nil {
		return false, err
	}
	// Set expiration for per-offer key if it's the first increment
	if perOfferCount == 1 {
		global_services.CacheService.Expire(perOfferKey, 24*time.Hour)
	}

	// Incr daily
	dailyCount, err := global_services.CacheService.Incr(dailyKey)
	if err != nil {
		return false, err
	}
	// Set expiration for per-offer key if it's the first increment
	if dailyCount == 1 {
		global_services.CacheService.Expire(dailyKey, 25*time.Hour)
	}

	return true, nil
}

// GeneratePost chỉ thực hiện generate và tăng limit, không kiểm tra limit nữa
func (s *OfferService) GeneratePost(ctx context.Context, userID uint, offerID, prompt string, maxTokens int, temperature float32) (content string, err error) {
	offerRemaining, dailyRemaining := s.GetPostGenerationLimit(userID, offerID)
	if offerRemaining <= 0 || dailyRemaining <= 0 {
		return "", fmt.Errorf("you have reached the generation limit for this offer or for today.")
	}

	content, err = global_services.AIService.GenerateResult(ctx, prompt, global.Config.MaxToken, global.Config.Temperature)
	if err != nil {
		return "", err
	}

	_, err = s.IncreaseGenerationPostLimit(userID, offerID)
	if err != nil {
		return "", err
	}

	return content, nil
}

// FindOfferPublicByID lấy offer theo id, visibleType và preload các quan hệ
func (s *OfferService) FindOfferPublicByID(id uint, lang string, relations []dto.RelationQuery) (*models.Offer, error) {
	return s.OfferRepository.FindOfferPublicByID(id, lang, relations)
}

// GetOfferTrackingDomain implementation
func (s *OfferService) GetOfferTrackingDomain(offerID uint) (string, error) {
	// 1. Get ALL active tracking domains (status=1), ordered by 'sort' ASC
	trackingDomains, err := s.OfferRepository.GetActiveTrackingDomains()
	if err != nil {
		return "", err
	}

	// 2. Get the specific tracking_domain_id assigned to the offer
	offerTrackingDomainID, err := s.OfferRepository.GetOfferTrackingDomainID(offerID)
	// If record not found, err might be non-nil depending on implementation.
	// But GetOfferTrackingDomainID handles "not found" by returning nil/error structure.
	// Actually, First() returns ErrRecordNotFound if offer doesn't exist.
	// We need to handle that.

	isNotFound := false
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			isNotFound = true
		} else {
			return "", err
		}
	}

	var targetID uint

	if isNotFound && len(trackingDomains) > 0 {
		targetID = trackingDomains[0].ID
	} else {
		// Found offer.
		if offerTrackingDomainID != nil {
			targetID = *offerTrackingDomainID
		} else {
			targetID = 0
		}
	}

	// 4. Match and return the domain name
	trackingDomainName := ""
	for _, td := range trackingDomains {
		if td.ID == targetID {
			trackingDomainName = td.Name
			break
		}
	}

	// If no match found (e.g. targetID is 0 or not in list), return empty string.
	return trackingDomainName, nil
}

func (s *OfferService) GetActiveCategoryItems() ([]models.CategoryItem, error) {
	return s.OfferRepository.GetActiveCategoryItems()
}

func (s *OfferService) GetFavoriteCategories(favoriteCategories string) ([]models.CategoryItem, error) {
	if favoriteCategories == "" {
		return []models.CategoryItem{}, nil
	}

	ids := strings.Split(favoriteCategories, ",")
	return s.OfferRepository.GetCategoryItemsByIDs(ids)
}

func (s *OfferService) GetOfferEcommerceSetting(offerID uint) (*models.OfferEcommerceSetting, error) {
	return s.OfferRepository.GetOfferEcommerceSetting(offerID)
}

func (s *OfferService) GetShortLink(longURL string) (string, error) {
	resp, err := http.Get("http://tinyurl.com/api-create.php?url=" + url.QueryEscape(longURL))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
