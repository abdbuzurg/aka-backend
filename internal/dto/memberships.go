package dto

import "time"

type CreateMembershipRequest struct {
	UserID  int64  `json:"userId" validate:"required,min=1"`
	Scope   string `json:"scope" validate:"required"`
	ScopeID *int64 `json:"scopeId,omitempty"`
	Role    string `json:"role" validate:"required"`
}

type UpdateMembershipRequest struct {
	ID      int64   `json:"id" validate:"required,min=1"`
	UserID  *int64  `json:"userId,omitempty" validate:"omitempty,min=1"`
	Scope   *string `json:"scope,omitempty"`
	ScopeID *int64  `json:"scopeId,omitempty"`
	Role    *string `json:"role,omitempty"`
}

type MembershipResponse struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userId"`
	Scope     string    `json:"scope"`
	ScopeID   int64     `json:"scopeId"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
