package people

import (
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/links"
	"app/models"
)

type person struct {
	models.User
	Admin bool `json:"admin"`
	Owner bool `json:"owner"`
}

type invitation struct {
	models.Invite
	Link string `json:"link"`
}

type UpdatePerson struct {
	Access models.UserAccess `json:"access"`
}

func (f *UpdatePerson) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Access, rule.Required, rule.In(models.AccessApproved, models.AccessBlocked)),
	)
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	invites, err := model.Query[models.Invite]().OrderBy("email").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	invitations := make([]invitation, len(invites))
	for i, invite := range invites {
		link, err := links.Invite(r, &invite)
		if err != nil {
			return web.Fail(err)
		}
		invitations[i] = invitation{Invite: invite, Link: link}
	}

	people := make([]person, len(users))
	for i, user := range users {
		people[i] = person{User: user, Admin: models.IsAdmin(r, &user), Owner: models.IsOwner(r, &user)}
	}

	return inertia.Render("People", inertia.Props{
		"people": people, "invites": invitations, "canChooseAdmins": models.IsOwner(r, models.CurrentUser(r)),
	})
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdatePerson]()
	if err != nil {
		return web.Fail(err)
	}
	if models.IsAdmin(r, &user) {
		return web.Invalid("access", lang.Get(r, "Admins always have access."))
	}

	user.Access = form.Access
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
