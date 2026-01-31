package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"context"
	"fmt"
)

func (s *Service) CreateMembership(ctx context.Context, req *dto.CreateMembershipRequest) (*dto.MembershipResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateMembershipParams{
		UserID:  req.UserID,
		Scope:   sqlc.ScopeType(req.Scope),
		ScopeID: req.ScopeID,
		Role:    req.Role,
	}

	createdMembership, err := s.store.CreateMembership(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateMembership(service) -> CreateMembership(repo) params %v: %w", createArgs, err))
	}

	return &dto.MembershipResponse{
		ID:        createdMembership.ID,
		UserID:    createdMembership.UserID,
		Scope:     stringFromAny(createdMembership.Scope),
		ScopeID:   int64FromPtr(createdMembership.ScopeID),
		Role:      createdMembership.Role,
		CreatedAt: createdMembership.CreatedAt.Time,
		UpdatedAt: createdMembership.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateMemebership(ctx context.Context, req *dto.UpdateMembershipRequest) (*dto.MembershipResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	scope := ""
	if req.Scope != nil {
		scope = *req.Scope
	}

	role := interface{}(nil)
	if req.Role != nil {
		role = *req.Role
	}

	updateArgs := sqlc.UpdateMemebershipParams{
		UserID: req.UserID,
		Scope: sqlc.NullScopeType{
			ScopeType: sqlc.ScopeType(scope),
			Valid:     req.Scope != nil,
		},
		ScopeID: req.ScopeID,
		Role:    role,
		ID:      req.ID,
	}

	updatedMembership, err := s.store.UpdateMemebership(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateMemebership(service) -> UpdateMemebership(repo) params %v: %w", updateArgs, err))
	}

	return &dto.MembershipResponse{
		ID:        updatedMembership.ID,
		UserID:    updatedMembership.UserID,
		Scope:     stringFromAny(updatedMembership.Scope),
		ScopeID:   int64FromPtr(updatedMembership.ScopeID),
		Role:      updatedMembership.Role,
		CreatedAt: updatedMembership.CreatedAt.Time,
		UpdatedAt: updatedMembership.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteMembershipByID(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteMembershipByID(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteMembershipByID(service) -> DeleteMembershipByID(repo) params %v: %w", id, err))
	}

	return nil
}
