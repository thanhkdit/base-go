package repositories

import (
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/offer/models"
	"go-base-api/app/modules/offer/requests"
	"go-base-api/app/scopes"
	"go-base-api/app/shared/dto"
	"go-base-api/app/shared/repositories"
	"math"

	"gorm.io/gorm"
)

type OfferRepository struct {
	*repositories.BaseRepository[models.Offer]
}

func NewOfferRepository(db *gorm.DB) *OfferRepository {
	return &OfferRepository{
		BaseRepository: repositories.NewBaseRepository[models.Offer](db),
	}
}

var (
	selectFields = []string{
		"offers.*",
		"COALESCE(offer_translations.title, offers.title) AS title",
		"COALESCE(offer_translations.detail, offers.detail) AS detail",
	}
)

const (
	CategoryStatusActive = 1
)

func (r *OfferRepository) GetOffers(req requests.GetOffersRequest, page int, perPage int, lang string) ([]models.Offer, *helpers.Pagination, error) {
	var offers []models.Offer
	var total int64

	baseQuery := r.DB.Model(&models.Offer{}).
		Select(selectFields).
		Joins("LEFT JOIN offer_translations ON offer_translations.offer_id = offers.id AND offer_translations.lang = ?", lang).
		Distinct().
		Scopes(scopes.OfferActivePublicTingX())

	if req.CategoryID != 0 {
		baseQuery = baseQuery.Where("offer_platforms.category_id = ?", req.CategoryID)
	}

	if req.GroupID != 0 {
		baseQuery = baseQuery.
			Joins("JOIN offer_category_items AS oci_grp ON oci_grp.offer_id = offers.id").
			Joins("JOIN group_item_relations AS gir_grp ON gir_grp.item_id = oci_grp.category_item_id").
			Where("gir_grp.group_id = ?", req.GroupID)
	}

	if req.Search != "" {
		baseQuery = baseQuery.Where("offer_translations.title LIKE ?", "%"+req.Search+"%")
	}

	if req.IsFeatured != nil {
		baseQuery = baseQuery.Where("offers.is_featured = ?", *req.IsFeatured)
	}

	if req.IsCashback != nil && *req.IsCashback == 1 {
		baseQuery = baseQuery.
			Joins("JOIN offer_category_items AS oci_cb ON oci_cb.offer_id = offers.id").
			Joins("JOIN group_item_relations AS gir_cb ON gir_cb.item_id = oci_cb.category_item_id").
			Joins("JOIN category_groups AS cg_cb ON cg_cb.id = gir_cb.group_id").
			Where("cg_cb.is_cashback = 1")
	}

	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, nil, err
	}

	err := baseQuery.
		Preload("OfferCategoryItems.CategoryItem.CategoryGroups").
		Preload("Advertiser", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "firstname", "lastname", "email", "image")
		}).
		Preload("OfferGoals", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "payout", "payout_for_affiliate", "offer_id", "type").
				Where("is_default = ?", models.OfferGoalDefault)
		}).
		Scopes(helpers.Paginate(page, perPage)).
		Order("offers.id DESC").
		Find(&offers).
		Error

	if err != nil {
		return nil, nil, err
	}

	pageCount := int(math.Ceil(float64(total) / float64(perPage)))
	meta := &helpers.Pagination{
		Total:     total,
		Page:      page,
		PerPage:   perPage,
		PageCount: pageCount,
	}

	return offers, meta, nil
}

func (r *OfferRepository) GetOffersByCategory(category configs.OfferCategory, search string, isFeatured *int, page int, perPage int, lang string) ([]models.Offer, *helpers.Pagination, error) {
	req := requests.GetOffersRequest{
		CategoryID: uint8(category),
		Search:     search,
		IsFeatured: isFeatured,
	}

	return r.GetOffers(req, page, perPage, lang)
}


func (r *OfferRepository) GetOffersInsuranceByTag(tagID string, input requests.GetOffersByTagRequest, page int, perPage int, lang string) ([]models.Offer, *helpers.Pagination, error) {
	var offers []models.Offer
	var total int64

	query := r.DB.Model(&models.Offer{}).
		Select(selectFields).
		Joins("LEFT JOIN offer_translations ON offer_translations.offer_id = offers.id AND offer_translations.lang = ?", lang).
		Joins("INNER JOIN offer_category_items ON offer_category_items.offer_id = offers.id").
		Distinct().
		Scopes(scopes.OfferActivePublicTingX())

	if tagID != "" {
		query = query.Where("offer_category_items.category_item_id = ?", tagID)
	}

	if input.Group != "" {
		query = query.Joins("INNER JOIN group_item_relations ON group_item_relations.item_id = offer_category_items.category_item_id").
			Where("group_item_relations.group_id = ?", input.Group)
	}

	if input.AdvertiserID != "" {
		query = query.Where("offers.advertiser_id = ?", input.AdvertiserID)
	}

	if input.Title != "" {
		query = query.Where("offers.title LIKE ?", "%"+input.Title+"%")
	}

	if input.IsFeatured != nil {
		query = query.Where("offers.is_featured = ?", *input.IsFeatured)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, nil, err
	}

	// Load related data.
	err := query.
		Preload("OfferCategoryItems.CategoryItem.CategoryGroups").
		Preload("Advertiser", func(db *gorm.DB) *gorm.DB {
			return db.
				Select("id", "firstname", "lastname", "email", "image")
		}).
		Preload("OfferGoals", func(db *gorm.DB) *gorm.DB {
			return db.
				Select("id", "payout", "payout_for_affiliate", "offer_id", "type").
				Where("is_default = ?", models.OfferGoalDefault)
		}).
		Scopes(helpers.Paginate(page, perPage)).
		Order("offers.id DESC").
		Find(&offers).Error

	if err != nil {
		return nil, nil, err
	}

	pageCount := int(math.Ceil(float64(total) / float64(perPage)))
	meta := &helpers.Pagination{
		Total:     total,
		Page:      page,
		PerPage:   perPage,
		PageCount: pageCount,
	}

	return offers, meta, nil
}

func (r *OfferRepository) GetTagsInCategoryInsurance() ([]models.Tag, error) {
	var tags []models.Tag

	err := r.DB.
		Where("title_vn IN ?", configs.TagInsurances).
		Where("status = ?", models.OfferStatusActive).
		Find(&tags).Error

	if err != nil {
		return nil, err
	}

	return tags, nil
}

func (r *OfferRepository) GetOfferSteps(offerId uint) ([]models.OfferStep, error) {
	var steps []models.OfferStep

	err := r.DB.
		Where("offer_steps.offer_id = ?", offerId).
		Find(&steps).Error

	if err != nil {
		return nil, err
	}

	return steps, nil
}

func (r *OfferRepository) GetPromptSettingByOfferId(offerId string) (models.OfferPromptSetting, error) {
	var offerPromptSetting models.OfferPromptSetting

	err := r.DB.
		Where("offer_prompt_settings.offer_id = ?", offerId).
		First(&offerPromptSetting).Error

	if err != nil {
		return models.OfferPromptSetting{}, err
	}

	return offerPromptSetting, nil
}

// FindOfferPublicByID lấy offer theo id, visibleType và preload các quan hệ
func (r *OfferRepository) FindOfferPublicByID(id uint, lang string, relations []dto.RelationQuery) (*models.Offer, error) {
	var entity models.Offer
	query := r.DB

	for _, relation := range relations {
		if relation.Scope != nil {
			query = query.Preload(relation.Name, relation.Scope)
		} else {
			query = query.Preload(relation.Name)
		}
	}

	selectFieldsWithCategory := append(
		selectFields,
		"offer_platforms.category_id",
	)

	if err := query.
		Select(selectFieldsWithCategory).
		Joins("LEFT JOIN offer_translations ON offer_translations.offer_id = offers.id AND offer_translations.lang = ?", lang).
		Scopes(scopes.OfferActivePublicTingX()).
		Where("offers.id = ?", id).
		First(&entity).Error; err != nil {
		return nil, err
	}

	return &entity, nil
}

func (r *OfferRepository) GetActiveTrackingDomains() ([]models.TrackingDomain, error) {
	var domains []models.TrackingDomain

	err := r.DB.Where("status = ?", models.TrackingDomainStatusActive).Order("sort ASC").Find(&domains).Error
	if err != nil {
		return nil, err
	}

	return domains, nil
}

var allowedOfferListSortFields = map[string]string{
	"id":    "offers.id",
	"title": "offers.title",
}

func (r *OfferRepository) GetOffersList(page int, perPage int, sortField string, sortDirection string, search string) ([]models.Offer, *helpers.Pagination, error) {
	var offers []models.Offer
	var total int64

	// Validate sort field
	dbField, ok := allowedOfferListSortFields[sortField]
	if !ok {
		dbField = "offers.id"
	}

	// Validate sort direction
	if sortDirection != "asc" && sortDirection != "desc" {
		sortDirection = "asc"
	}

	orderClause := dbField + " " + sortDirection

	baseQuery := r.DB.Model(&models.Offer{}).
		Select("offers.id", "offers.title").
		Distinct().
		Scopes(scopes.OfferActivePublicTingX())

	if search != "" {
		baseQuery = baseQuery.Where("CAST(offers.id AS CHAR) LIKE ? OR offers.title LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, nil, err
	}

	err := baseQuery.
		Scopes(helpers.Paginate(page, perPage)).
		Order(orderClause).
		Find(&offers).Error

	if err != nil {
		return nil, nil, err
	}

	pageCount := int(math.Ceil(float64(total) / float64(perPage)))
	meta := &helpers.Pagination{
		Total:     total,
		Page:      page,
		PerPage:   perPage,
		PageCount: pageCount,
	}

	return offers, meta, nil
}

func (r *OfferRepository) GetOfferTrackingDomainID(offerID uint) (*uint, error) {
	var offer models.Offer

	err := r.DB.Select("id, tracking_domain_id").Where("id = ?", offerID).First(&offer).Error
	if err != nil {
		return nil, err
	}

	if offer.TrackingDomainID == nil {
		return nil, nil
	}

	return offer.TrackingDomainID, nil
}

func (r *OfferRepository) GetActiveCategoryItems() ([]models.CategoryItem, error) {
	var items []models.CategoryItem
	err := r.DB.Select("id", "title", "image").Where("status = ?", CategoryStatusActive).Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *OfferRepository) GetCategoryItemsByIDs(ids []string) ([]models.CategoryItem, error) {
	var items []models.CategoryItem
	err := r.DB.Select("id", "title", "image").
		Where("id IN ?", ids).
		Where("status = ?", CategoryStatusActive).
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *OfferRepository) GetOfferEcommerceSetting(offerID uint) (*models.OfferEcommerceSetting, error) {
	var setting models.OfferEcommerceSetting
	err := r.DB.Where("offer_id = ?", offerID).First(&setting).Error
	if err != nil {
		return nil, err
	}
	return &setting, nil
}
