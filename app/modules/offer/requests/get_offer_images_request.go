package requests

type GetOfferImagesRequest struct {
	OfferID uint   `form:"offer_id" binding:"required"`
	Type    string `form:"type"`
}
