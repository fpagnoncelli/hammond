package models

type CreateOdoReadingRequest struct {
	Date       string `json:"date" binding:"required,datetime=2006-01-02"`
	OdoReading int    `json:"odoReading" binding:"required,min=1"`
	Comments   string `json:"comments" binding:"max=500"`
}
