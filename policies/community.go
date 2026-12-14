// Package policies says who may do what.
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/modules/community"
	"app/modules/community/access"
)

// ModerateContent allows working through reports, suspending accounts and reading the audit log.
func ModerateContent() auth.Ability[models.User] { return permitted(community.Moderate) }

// ReviewKnowledge allows deciding what becomes reference knowledge and withdrawing it.
func ReviewKnowledge() auth.Ability[models.User] { return permitted(community.Review) }

// ManageRoles allows giving and taking roles.
func ManageRoles() auth.Ability[models.User] { return permitted(community.ManageRoles) }

func permitted(permission string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		viewer, err := access.ViewerOf(ctx, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(viewer.May(permission) == nil)
	}
}
