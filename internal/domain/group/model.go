package group

type Group struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Members int    `json:"members"`
	OwnerID string `json:"ownerId"`
	IsOwner bool   `json:"isOwner"`
}

type Member struct {
	ID          string  `json:"id"`
	DisplayName string  `json:"displayName"`
	Email       string  `json:"email"`
	Nickname    *string `json:"nickname"`
}
