// Package commands holds Honeydew's console commands.
package commands

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"honeydew/models"
)

var All = []laravel.Command{&ResetPassword{}}

// ResetPassword gives a member a new password, for installs that can't send email.
type ResetPassword struct{}

func (*ResetPassword) Name() string        { return "member:password" }
func (*ResetPassword) Description() string { return "Give a member a new password and print it" }

func (*ResetPassword) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "The member's email address", Required: true}}
}

func (*ResetPassword) Run(ctx context.Context, c *console.Console) error {
	member, err := model.Query[models.User]().WhereEq("email", strings.ToLower(c.Args[0])).First(ctx)
	if db.IsNotFound(err) {
		c.Errorf("No member has the email address %s.", c.Args[0])

		return console.Exit(1)
	}
	if err != nil {
		return err
	}

	password := str.Random(16)
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &member, db.Values{"password": hashed}); err != nil {
		return err
	}
	c.Successf("%s's new password is %s", member.Name, password)

	return nil
}
