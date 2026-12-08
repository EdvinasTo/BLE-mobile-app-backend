package friendrequest

import "time"

type FriendRequest struct {
	ID                              string     `json:"id"`
	SenderID                        string     `json:"senderId"`
	SenderEmail                     string     `json:"senderEmail"`
	SenderDisplayName               string     `json:"senderDisplayName"`
	RecipientID                     string     `json:"recipientId"`
	RecipientEmail                  string     `json:"recipientEmail"`
	RecipientDisplayName            string     `json:"recipientDisplayName"`
	SenderConnectionTypeID          string     `json:"senderConnectionTypeId"`
	SenderConnectionType            string     `json:"senderConnectionTypeName"`
	SenderConnectionTypeDescription string     `json:"senderConnectionTypeDescription"`
	Status                          string     `json:"status"`
	CreatedAt                       time.Time  `json:"createdAt"`
	RespondedAt                     *time.Time `json:"respondedAt,omitempty"`
}
