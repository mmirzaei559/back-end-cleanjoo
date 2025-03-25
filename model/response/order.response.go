package response

type OrderResponse struct {
	ID         uint `json:"id" `
	UserID     uint `json:"user_id" `
	User       UserResponse
	Products   []ProductResponse
	TotalPrice float64
}
